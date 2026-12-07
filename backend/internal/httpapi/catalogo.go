package httpapi

// HU-03 Catálogo público (sin sesión). Paginado desde la versión 1.1.0.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/JosePabloOcampo1212/emprendedoras-incremento/backend/internal/producto"
)

// publico es lo que se muestra a visitantes: sin estado, motivo ni ids internos de usuario.
type publico struct {
	ID          int64  `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Precio      int64  `json:"precio"`
	CategoriaID int64  `json:"categoriaId"`
	Categoria   string `json:"categoria"`
	ImagenURL   string `json:"imagenUrl,omitempty"`
	ImagenAlt   string `json:"imagenAlt,omitempty"`
	Negocio     string `json:"negocio"`
}

func (s *Servidor) catalogo(w http.ResponseWriter, r *http.Request) {
	var categoriaID int64
	if v := r.URL.Query().Get("categoria"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			responderError(w, http.StatusBadRequest, "Categoría inválida.")
			return
		}
		categoriaID = id
	}

	numero := 1
	if v := r.URL.Query().Get("pagina"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			responderError(w, http.StatusBadRequest, "Página inválida.")
			return
		}
		numero = n
	}

	pag, err := producto.ListarPublicados(r.Context(), s.db, categoriaID, numero)
	if err != nil {
		errorInterno(w, err)
		return
	}

	salida := make([]publico, 0, len(pag.Productos))
	for _, p := range pag.Productos {
		salida = append(salida, publico{
			ID: p.ID, Nombre: p.Nombre, Descripcion: p.Descripcion, Precio: p.Precio,
			CategoriaID: p.CategoriaID, Categoria: p.Categoria,
			ImagenURL: p.ImagenURL, ImagenAlt: p.ImagenAlt, Negocio: p.Negocio,
		})
	}

	// Caché con validación (ETag): el navegador siempre pregunta, pero si el catálogo
	// no cambió recibe 304 sin cuerpo y ahorra datos. Antes se usaba max-age=30 y el
	// catálogo quedaba desactualizado hasta 30 s después de aprobar un producto (DEF-04).
	cuerpo, err := json.Marshal(salida)
	if err != nil {
		errorInterno(w, err)
		return
	}
	// La paginación va en cabeceras para que el cuerpo siga siendo la misma lista
	// que en la versión 1.0.0. El total entra en el ETag porque cambia la navegación.
	total := strconv.Itoa(pag.Total)
	suma := sha256.Sum256(append(cuerpo, total...))
	etag := `"` + hex.EncodeToString(suma[:8]) + `"`

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Total-Productos", total)
	w.Header().Set("X-Pagina", strconv.Itoa(pag.Numero))
	w.Header().Set("X-Total-Paginas", strconv.Itoa(pag.TotalPaginas))
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(cuerpo)
}
