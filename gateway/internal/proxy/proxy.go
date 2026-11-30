// Package proxy implementa el routing semántico del gateway: elige el servicio
// destino por prefijo de ruta, aplica el timeout de esa ruta, propaga el
// correlation ID y nunca expone rutas /internal/*.
package proxy

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/GuadiViti/Arquitectura-de-Software/gateway/internal/balance"
	gwconfig "github.com/GuadiViti/Arquitectura-de-Software/gateway/internal/config"
	"github.com/GuadiViti/Arquitectura-de-Software/pkg/access"
	"github.com/GuadiViti/Arquitectura-de-Software/pkg/correlation"
	"github.com/GuadiViti/Arquitectura-de-Software/pkg/httpx"
	"github.com/GuadiViti/Arquitectura-de-Software/pkg/problem"
)

type route struct {
	prefix  string
	service string
	timeout time.Duration
	proxy   *httputil.ReverseProxy
}

// Proxy reenvía solicitudes a los servicios internos.
type Proxy struct {
	serviceKey string
	verifier   *access.Verifier
	routes     []route
	log        *slog.Logger
	limits     *Limits
	// balanceadores por servicio con más de una instancia (etapa 12, parte B).
	balanceadores map[string]*balance.Balanceador
}

// instanciaKey guarda en el contexto la instancia elegida para la solicitud.
type instanciaKey struct{}

// WithBalanceadores reparte las solicitudes de esos servicios entre sus
// instancias elegibles (ADR-012 v3).
func (p *Proxy) WithBalanceadores(b map[string]*balance.Balanceador) {
	p.balanceadores = b
}

// Pool hacia los servicios (etapa 9 de la entrega final, D-88). El transporte
// por defecto de Go conserva 2 conexiones ociosas por destino: con más de 2
// solicitudes simultáneas cierra y abre conexiones sin parar, agota los puertos
// efímeros y el destino queda inaccesible (502). 64 cubre la concurrencia medida.
const (
	MaxConexionesOciosasPorServicio = 64
	MaxConexionesOciosas            = 256
	VidaConexionOciosa              = 90 * time.Second
)

// NewTransport devuelve el transporte del gateway hacia los servicios internos.
func NewTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = MaxConexionesOciosas
	t.MaxIdleConnsPerHost = MaxConexionesOciosasPorServicio
	t.IdleConnTimeout = VidaConexionOciosa
	return t
}

// New crea el proxy a partir de la configuración. transport puede ser nil (usa http.DefaultTransport).
func New(cfg gwconfig.Config, transport http.RoundTripper, log *slog.Logger) (*Proxy, error) {
	if transport == nil {
		transport = http.DefaultTransport
	}
	p := &Proxy{log: log, serviceKey: cfg.InternalServiceKey}
	if cfg.JWTPublicKey != "" {
		verifier, err := access.NewVerifier(cfg.JWTPublicKey)
		if err != nil {
			return nil, errors.New("GATEWAY_JWT_PUBLIC_KEY inválida: requiere clave pública RSA PEM de al menos 2048 bits")
		}
		p.verifier = verifier
	}
	for _, r := range cfg.Routes {
		svc, ok := cfg.Service(r.Service)
		if !ok {
			return nil, errors.New("la ruta " + r.Prefix + " apunta a un servicio desconocido: " + r.Service)
		}
		target := svc.URL
		service := svc.Name
		rp := &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				target := target
				if inst, ok := pr.In.Context().Value(instanciaKey{}).(*balance.Instancia); ok {
					target = inst.URL
				}
				pr.SetURL(target)
				pr.Out.Header.Del(problem.ForwardedPrefixHeader)
				if r.Prefix == "/partner-api/v1" || r.Prefix == "/partner-api/v2" {
					pr.Out.URL.Path = strings.TrimPrefix(pr.Out.URL.Path, "/partner-api")
					pr.Out.URL.RawPath = ""
					// Benefits recibe /v2/...; el prefijo permite informar en
					// instance la ruta pública que usó el partner.
					pr.Out.Header.Set(problem.ForwardedPrefixHeader, problem.PartnerPrefix)
				}
				pr.SetXForwarded()
				pr.Out.Host = target.Host
				if id := correlation.FromContext(pr.In.Context()); id != "" {
					pr.Out.Header.Set(correlation.Header, id)
				}
			},
			Transport: transport,
			// El gateway ya respondió X-Correlation-ID con el mismo valor que
			// propagó; se descarta el del servicio para no duplicar el header.
			ModifyResponse: func(res *http.Response) error {
				res.Header.Del(correlation.Header)
				return nil
			},
			ErrorHandler: p.errorHandler(service, strings.HasPrefix(r.Prefix, "/partner-api/v")),
		}
		p.routes = append(p.routes, route{prefix: r.Prefix, service: service, timeout: r.Timeout, proxy: rp})
	}
	return p, nil
}

// Handler devuelve el handler de Gin que atiende toda ruta no registrada explícitamente.
func (p *Proxy) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if partnerPath(c.Request.URL.Path) {
			c.Request = problem.PartnerRequest(c.Request)
			c.Header(correlation.Header, correlation.FromContext(c.Request.Context()))
		}
		p.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

// ServeHTTP implementa http.Handler.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	partner := partnerPath(r.URL.Path)
	if partner {
		r = problem.PartnerRequest(r)
		w.Header().Set(correlation.Header, correlation.FromContext(r.Context()))
	}
	// No se confía en identidad ni cabeceras internas enviadas por el cliente.
	for key := range r.Header {
		lower := strings.ToLower(key)
		if lower == "x-user-id" || lower == "x-user-role" || lower == "x-partner-id" || strings.HasPrefix(lower, "x-internal-") {
			r.Header.Del(key)
		}
	}
	cleaned := cleanPath(r.URL.Path)
	if isInternal(cleaned) {
		if partner {
			problem.WritePartnerHTTP(w, r, problem.New(400, "INVALID_REQUEST", "Solicitud inválida", "Ruta no disponible."))
			return
		}
		problem.WriteHTTP(w, r, problem.NotFound("No existe el recurso "+r.URL.Path+"."))
		return
	}
	rt, ok := p.match(cleaned)
	if !ok {
		problem.WriteHTTP(w, r, problem.NotFound("No existe el recurso "+r.URL.Path+"."))
		return
	}
	if strings.HasPrefix(cleaned, "/api/v1/") && !publicAuth(r.Method, cleaned) {
		if publicRead(r.Method, cleaned) {
			p.anonymous(r)
		} else if !p.authenticate(w, r, cleaned) {
			return
		}
	}
	// Control de tráfico después de autenticar (§5.1 paso 7): el usuario se
	// identifica por su sub verificado, nunca por datos que mande el cliente.
	if !p.allow(w, r, cleaned, partner) {
		return
	}

	// Los cupos en vivo (D-103) son una conexión abierta: no llevan el timeout de
	// la ruta. Siguen autenticados y con control de tráfico; Booking la corta a
	// los 10 minutos y el navegador se reconecta.
	ctx, cancel := context.WithTimeout(r.Context(), rt.timeout)
	if EsStream(r.Method, cleaned) {
		cancel()
		ctx, cancel = context.WithCancel(r.Context())
	}
	defer cancel()
	if b, ok := p.balanceadores[rt.service]; ok {
		inst, err := b.Elegir()
		if err != nil {
			// Ninguna instancia pasó sus chequeos: se rechaza enseguida en lugar
			// de esperar el timeout contra un destino caído.
			p.log.ErrorContext(r.Context(), "servicio sin instancias disponibles", slog.String("upstream", rt.service))
			w.Header().Set("Retry-After", "5")
			if partner {
				// El contrato de partners solo define 502 UNAVAILABLE para esto (D-44).
				problem.WritePartnerHTTP(w, r, problem.New(502, "UNAVAILABLE", "Servicio no disponible", "No se pudo alcanzar el Club de Beneficios."))
				return
			}
			problem.WriteHTTP(w, r, problem.New(http.StatusServiceUnavailable, problem.CodeDependencyUnavailable,
				"Servicio no disponible", "El servicio "+rt.service+" no está disponible. Reintentá en unos segundos."))
			return
		}
		ctx = context.WithValue(ctx, instanciaKey{}, inst)
	}
	out := r.WithContext(ctx)
	u := *r.URL
	u.Path = cleaned
	u.RawPath = ""
	out.URL = &u
	rt.proxy.ServeHTTP(w, out)
}

// EsStream identifica la única ruta de Server-Sent Events de la API (D-103).
func EsStream(method, cleaned string) bool {
	return method == http.MethodGet && cleaned == "/api/v1/classes/stream"
}

func partnerPath(p string) bool {
	return p == "/partner-api/v1" || strings.HasPrefix(p, "/partner-api/v1/") ||
		p == "/partner-api/v2" || strings.HasPrefix(p, "/partner-api/v2/")
}

func (p *Proxy) match(cleaned string) (route, bool) {
	for _, rt := range p.routes {
		if cleaned == rt.prefix || strings.HasPrefix(cleaned, rt.prefix+"/") {
			return rt, true
		}
	}
	return route{}, false
}

func (p *Proxy) errorHandler(service string, partner bool) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(r.Context().Err(), context.DeadlineExceeded) {
			p.log.WarnContext(r.Context(), "timeout esperando al servicio",
				slog.String("upstream", service), slog.String("path", httpx.SafeLogPath(r.URL.Path)))
			if partner {
				problem.WritePartnerHTTP(w, r, problem.New(504, "TIMEOUT", "Tiempo de espera agotado", "La operación puede haberse confirmado; reintentá con la misma clave."))
				return
			}
			problem.WriteHTTP(w, r, problem.New(http.StatusGatewayTimeout, problem.CodeTimeout,
				"Tiempo de espera agotado", "El servicio "+service+" no respondió a tiempo."))
			return
		}
		if errors.Is(err, context.Canceled) {
			// El cliente cortó la conexión: no hay a quién responder.
			return
		}
		attrs := []any{slog.String("upstream", service), slog.String("path", httpx.SafeLogPath(r.URL.Path))}
		if inst, ok := r.Context().Value(instanciaKey{}).(*balance.Instancia); ok {
			attrs = append(attrs, slog.String("instancia", inst.Nombre))
		}
		p.log.ErrorContext(r.Context(), "servicio no disponible", attrs...)
		if partner {
			w.Header().Set("Retry-After", "1")
			problem.WritePartnerHTTP(w, r, problem.New(502, "UNAVAILABLE", "Servicio no disponible", "No se pudo alcanzar el Club de Beneficios."))
			return
		}
		problem.WriteHTTP(w, r, problem.New(http.StatusBadGateway, problem.CodeDependencyUnavailable,
			"Servicio no disponible", "El servicio "+service+" no está disponible."))
	}
}

// cleanPath normaliza la ruta (resuelve "..", "//") para que el routing y lo que
// se reenvía sean exactamente lo mismo.
func cleanPath(p string) string {
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

// isInternal indica si algún segmento de la ruta es "internal".
func isInternal(cleaned string) bool {
	for _, seg := range strings.Split(cleaned, "/") {
		if strings.EqualFold(seg, "internal") {
			return true
		}
	}
	return false
}

// MetricasBalanceo devuelve las métricas de todos los balanceadores.
func (p *Proxy) MetricasBalanceo() string {
	nombres := make([]string, 0, len(p.balanceadores))
	for n := range p.balanceadores {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	var b strings.Builder
	if len(nombres) > 0 {
		b.WriteString("# TYPE gateway_balancer_instance_up gauge\n# TYPE gateway_balancer_requests_total counter\n# TYPE gateway_balancer_removals_total counter\n# TYPE gateway_balancer_restorations_total counter\n")
	}
	for _, n := range nombres {
		b.WriteString(p.balanceadores[n].Metricas())
	}
	return b.String()
}
