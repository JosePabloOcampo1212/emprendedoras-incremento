package auth

import (
	"testing"
	"time"
)

// CP-30 (unitaria): el bloqueo vence a los 15 minutos y un ingreso correcto reinicia el conteo.
func TestLimiteIntentos_VenceYSeReinicia(t *testing.T) {
	ahora := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	l := NuevoLimiteIntentos()
	l.ahora = func() time.Time { return ahora }

	for range MaxIntentos - 1 {
		l.Fallo("a@asociacion.test")
	}
	if b, _ := l.Bloqueado("a@asociacion.test"); b {
		t.Fatal("con 4 fallos todavía no debe bloquear")
	}
	l.Fallo("a@asociacion.test")
	if b, falta := l.Bloqueado("a@asociacion.test"); !b || falta != DuracionBloqueo {
		t.Fatalf("al quinto fallo debe bloquear 15 min; bloqueado=%v falta=%v", b, falta)
	}
	ahora = ahora.Add(DuracionBloqueo + time.Second)
	if b, _ := l.Bloqueado("a@asociacion.test"); b {
		t.Fatal("el bloqueo debe vencer a los 15 minutos")
	}

	l.Fallo("b@asociacion.test")
	l.Fallo("b@asociacion.test")
	l.Exito("b@asociacion.test")
	for range MaxIntentos - 1 {
		l.Fallo("b@asociacion.test")
	}
	if b, _ := l.Bloqueado("b@asociacion.test"); b {
		t.Fatal("un ingreso correcto debe reiniciar el conteo")
	}
}

// CP-31 (unitaria): los fallos viejos, fuera de la ventana de 15 minutos, no cuentan.
func TestLimiteIntentos_VentanaDeTiempo(t *testing.T) {
	ahora := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	l := NuevoLimiteIntentos()
	l.ahora = func() time.Time { return ahora }
	for range MaxIntentos - 1 {
		l.Fallo("c@asociacion.test")
	}
	ahora = ahora.Add(VentanaIntentos + time.Minute)
	l.Fallo("c@asociacion.test")
	if b, _ := l.Bloqueado("c@asociacion.test"); b {
		t.Fatal("los fallos fuera de la ventana no deben sumar")
	}
}
