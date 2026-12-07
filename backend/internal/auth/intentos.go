package auth

// Límite de intentos fallidos de inicio de sesión (versión 1.1.0).
// Era una limitación declarada en el Proyecto 1: sin límite, se podían probar
// claves sin fin contra una cuenta (OWASP A07:2021).

import (
	"sync"
	"time"
)

const (
	MaxIntentos     = 5                // fallos permitidos dentro de la ventana
	VentanaIntentos = 15 * time.Minute // tiempo en que se cuentan los fallos
	DuracionBloqueo = 15 * time.Minute // espera después del quinto fallo
)

type registroIntentos struct {
	fallos  int
	desde   time.Time
	bloqueo time.Time
}

// LimiteIntentos cuenta fallos por correo en memoria. Si el servidor se reinicia
// el conteo vuelve a cero; para varias instancias habría que guardarlo en la base.
type LimiteIntentos struct {
	mu        sync.Mutex
	registros map[string]*registroIntentos
	ahora     func() time.Time // se reemplaza en las pruebas
}

func NuevoLimiteIntentos() *LimiteIntentos {
	return &LimiteIntentos{registros: map[string]*registroIntentos{}, ahora: time.Now}
}

// Bloqueado indica si el correo debe esperar y cuánto falta.
func (l *LimiteIntentos) Bloqueado(correo string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	r, ok := l.registros[correo]
	if !ok {
		return false, 0
	}
	if falta := r.bloqueo.Sub(l.ahora()); falta > 0 {
		return true, falta
	}
	return false, 0
}

// Fallo suma un intento fallido; al llegar a MaxIntentos bloquea el correo.
func (l *LimiteIntentos) Fallo(correo string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	ahora := l.ahora()
	r, ok := l.registros[correo]
	if !ok || ahora.Sub(r.desde) > VentanaIntentos {
		r = &registroIntentos{desde: ahora}
		l.registros[correo] = r
	}
	r.fallos++
	if r.fallos >= MaxIntentos {
		r.bloqueo = ahora.Add(DuracionBloqueo)
		r.fallos = 0
		r.desde = ahora
	}
}

// Exito borra el conteo de un correo después de un ingreso correcto.
func (l *LimiteIntentos) Exito(correo string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.registros, correo)
}
