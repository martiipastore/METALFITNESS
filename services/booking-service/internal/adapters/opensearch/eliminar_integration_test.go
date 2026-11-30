// CA-06.6 y D-107 con OpenSearch real: una clase de una actividad borrada sale
// del índice, y un evento viejo no la borra.
package opensearch

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/domain"
)

func TestEliminarClaseDelIndice(t *testing.T) {
	c := nuevoOpenSearch(t)
	ctx := context.Background()
	require.NoError(t, c.CrearIndice(ctx, "clases-eliminar"))
	_, err := c.Apuntar(ctx, "clases-eliminar")
	require.NoError(t, err)

	dia := time.Now().In(domain.Zona).AddDate(0, 0, 2).Format(time.DateOnly)
	cl := claseN(1, uuidN(101), zona(t, dia, 9, 0), 10, 0)
	cl.Version = 3
	ok, err := c.Indexar(ctx, cl)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = c.EliminarClase(ctx, cl.ID, 2)
	require.NoError(t, err)
	require.False(t, ok, "un evento más viejo que el documento no lo borra")

	ok, err = c.EliminarClase(ctx, cl.ID, 4)
	require.NoError(t, err)
	require.True(t, ok)
	refrescar(t, c)
	desde, err := domain.ParseFecha(dia)
	require.NoError(t, err)
	page, err := c.Buscar(ctx, domain.FiltroClases{Desde: desde, Hasta: desde.AddDate(0, 0, 1), Pagina: 1, Tamano: 20}, time.Now())
	require.NoError(t, err)
	require.Zero(t, page.Total, "la clase ya no aparece en la agenda")

	ok, err = c.EliminarClase(ctx, cl.ID, 5)
	require.NoError(t, err)
	require.False(t, ok, "repetir el evento no falla")
}
