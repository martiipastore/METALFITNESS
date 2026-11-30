// CA-06.6, D-107: el indexer quita del índice las clases de una actividad borrada.
package application

import (
	"context"
	"testing"
	"time"

	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/domain"
)

type indiceRegistro struct{ indexadas, eliminadas []string }

func (i *indiceRegistro) Indexar(_ context.Context, c domain.Clase) (bool, error) {
	i.indexadas = append(i.indexadas, c.ID)
	return true, nil
}
func (i *indiceRegistro) EliminarClase(_ context.Context, id string, _ int64) (bool, error) {
	i.eliminadas = append(i.eliminadas, id)
	return true, nil
}

func TestIndexadorEliminaClaseDeActividadBorrada(t *testing.T) {
	inicio := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	ev := func(id, estado string) domain.EventoClase {
		return domain.EventoClase{OcurridoEn: inicio, Clase: domain.Clase{ID: id, ActividadID: "a", ActividadNombre: "CrossFit", ProfesorID: "p",
			Version: 2, Estado: estado, Inicio: inicio, Fin: inicio.Add(time.Hour), Capacidad: 10}}
	}
	idx := &indiceRegistro{}
	ix := NewIndexador(idx, reloj{inicio})
	for _, e := range []domain.EventoClase{ev("c1", domain.ClaseProgramada), ev("c2", domain.ClaseEliminada)} {
		if _, err := ix.Aplicar(context.Background(), e); err != nil {
			t.Fatal(err)
		}
	}
	if len(idx.indexadas) != 1 || idx.indexadas[0] != "c1" || len(idx.eliminadas) != 1 || idx.eliminadas[0] != "c2" {
		t.Errorf("indexadas=%v eliminadas=%v", idx.indexadas, idx.eliminadas)
	}
}
