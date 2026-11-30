// CA-06.6, D-107: DELETE /activities/{id} solo para el administrador.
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

	"github.com/GuadiViti/Arquitectura-de-Software/pkg/access"
	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/application"
	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/domain"
	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/ports"
)

const conHistorialID = "00000000-0000-4000-8000-000000000002"

type catalogoBorrable struct {
	ports.Catalogo
	borradas []string
}

func (c *catalogoBorrable) EliminarActividad(_ context.Context, _, id string, validar func(domain.Actividad, bool) error) error {
	if err := validar(domain.Actividad{ID: id, Nombre: "CrossFit", CapacidadMaxima: 12}, id == conHistorialID); err != nil {
		return err
	}
	c.borradas = append(c.borradas, id)
	return nil
}

func TestCA06_6EliminarActividadHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("k", 32)
	cat := &catalogoBorrable{}
	r := gin.New()
	Register(r, application.New(cat, nil, nil, nil), secret, time.Now)
	borrar := func(id, rol string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(nethttp.MethodDelete, "/api/v1/activities/"+id, nil)
		req.Header.Set("X-Internal-Service-Key", secret)
		req.Header.Set("X-User-Id", "00000000-0000-4000-8000-000000000099")
		req.Header.Set("X-User-Role", rol)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}
	const libre = "00000000-0000-4000-8000-000000000001"

	require.Equal(t, 403, borrar(libre, access.Student).Code)
	require.Empty(t, cat.borradas)
	require.Equal(t, 204, borrar(libre, access.Admin).Code)
	require.Equal(t, []string{libre}, cat.borradas)
	rec := borrar(conHistorialID, access.Admin)
	require.Equal(t, 409, rec.Code)
	require.Contains(t, rec.Body.String(), "ACTIVIDAD_CON_HISTORIAL")
	require.Equal(t, 400, borrar("no-es-uuid", access.Admin).Code)
}
