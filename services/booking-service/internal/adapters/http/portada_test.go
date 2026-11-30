// D-106: la portada pública muestra las actividades que carga el administrador.
package http

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/application"
	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/domain"
	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/ports"
)

type catalogoPortada struct {
	ports.Catalogo
	items []domain.Actividad
}

func (c catalogoPortada) Actividades(context.Context) ([]domain.Actividad, error) {
	return c.items, nil
}

func TestPortadaSoloNombresDeActividadesActivas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("k", 32)
	cat := catalogoPortada{items: []domain.Actividad{
		{ID: "a1", Nombre: "Musculación", CapacidadMaxima: 50, Musculacion: true, Activa: true},
		{ID: "a2", Nombre: "CrossFit", CapacidadMaxima: 12, Activa: true},
		{ID: "a3", Nombre: "Spinning", CapacidadMaxima: 20, Activa: false},
	}}
	r := gin.New()
	Register(r, application.New(cat, nil, nil, nil), secret, time.Now)
	pedir := func(path string, headers map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(nethttp.MethodGet, path, nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	rec := pedir("/api/v1/activities/public", map[string]string{"X-Internal-Service-Key": secret})
	require.Equal(t, 200, rec.Code)
	require.JSONEq(t, `{"items":[{"nombre":"Musculación"},{"nombre":"CrossFit"}]}`, rec.Body.String(),
		"solo nombres de las activas, en el orden del catálogo; sin id ni cupos")

	require.Equal(t, 401, pedir("/api/v1/activities/public", nil).Code, "solo a través del gateway")
	require.Equal(t, 401, pedir("/api/v1/activities/public", map[string]string{"X-Internal-Service-Key": "otra"}).Code)
	require.Equal(t, 400, pedir("/api/v1/activities/public?todas=1", map[string]string{"X-Internal-Service-Key": secret}).Code)
	require.Equal(t, 401, pedir("/api/v1/activities", map[string]string{"X-Internal-Service-Key": secret}).Code,
		"el catálogo completo sigue exigiendo identidad")
}
