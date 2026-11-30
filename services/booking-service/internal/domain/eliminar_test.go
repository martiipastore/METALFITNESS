package domain

import (
	"errors"
	"testing"
	"time"
)

// CA-06.6, D-107: solo se borra una actividad sin historial y nunca Musculación.
func TestCA06_6PuedeEliminarse(t *testing.T) {
	cross := Actividad{Nombre: "CrossFit", CapacidadMaxima: 12, Activa: true}
	if err := cross.PuedeEliminarse(false); err != nil {
		t.Errorf("sin reservas debe poder borrarse: %v", err)
	}
	if err := cross.PuedeEliminarse(true); !errors.Is(err, ErrActividadConHistorial) {
		t.Errorf("con reservas o asistencias: %v", err)
	}
	muscu := Actividad{Nombre: "Musculación", CapacidadMaxima: 50, Musculacion: true, Activa: true}
	if err := muscu.PuedeEliminarse(false); !errors.Is(err, ErrTransicionInvalida) {
		t.Errorf("Musculación es fija: %v", err)
	}
}

// El evento de una clase eliminada es válido para el indexer.
func TestEventoClaseEliminadaEsValido(t *testing.T) {
	inicio := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	e := EventoClase{OcurridoEn: inicio, Clase: Clase{ID: "c", ActividadID: "a", ActividadNombre: "CrossFit", ProfesorID: "p",
		Version: 2, Estado: ClaseEliminada, Inicio: inicio, Fin: inicio.Add(time.Hour), Capacidad: 10}}
	if !e.Valido() {
		t.Error("ELIMINADA debe aceptarse")
	}
	e.Clase.Estado = "OTRO"
	if e.Valido() {
		t.Error("un estado desconocido no se acepta")
	}
}
