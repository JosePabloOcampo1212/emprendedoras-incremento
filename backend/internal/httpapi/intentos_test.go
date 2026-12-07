package httpapi

// Prueba de integración del límite de intentos de inicio de sesión (versión 1.1.0).

import (
	"net/http"
	"testing"
)

// CP-29 (seguridad): al quinto fallo el correo se bloquea; la clave correcta también
// recibe 429 mientras dura el bloqueo, y otra cuenta no se ve afectada.
func TestLogin_LimiteDeIntentos(t *testing.T) {
	_, ts := nuevoEntorno(t)
	c := clienteConCookies(t)
	for i := 1; i <= 5; i++ {
		if r := login(t, c, ts.URL, "emprendedora2@asociacion.test", "clave-equivocada"); r.StatusCode != http.StatusUnauthorized {
			t.Fatalf("intento %d: estado %d, se esperaba 401", i, r.StatusCode)
		}
	}
	r := login(t, c, ts.URL, "emprendedora2@asociacion.test", claveDePrueba)
	if r.StatusCode != http.StatusTooManyRequests || r.Header.Get("Retry-After") == "" {
		t.Fatalf("después de 5 fallos: estado %d, se esperaba 429 con Retry-After", r.StatusCode)
	}
	if r := login(t, c, ts.URL, "emprendedora1@asociacion.test", claveDePrueba); r.StatusCode != http.StatusOK {
		t.Fatalf("otra cuenta: estado %d, se esperaba 200", r.StatusCode)
	}
}
