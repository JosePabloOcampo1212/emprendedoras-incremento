package httpapi

// HU-04 Archivar y restaurar, y HU-05 Corregir un producto devuelto (rol emprendedora).

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JosePabloOcampo1212/emprendedoras-incremento/backend/internal/producto"
)

func idDeRuta(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		responderError(w, http.StatusNotFound, "Producto no encontrado.")
		return 0, false
	}
	return id, true
}

func (s *Servidor) archivarProducto(w http.ResponseWriter, r *http.Request) {
	s.cambiarPropio(w, r, producto.EstadoArchivado, "Archivado por la emprendedora")
}

func (s *Servidor) restaurarProducto(w http.ResponseWriter, r *http.Request) {
	s.cambiarPropio(w, r, producto.EstadoPendiente, "Restaurado; vuelve a revisión")
}

func (s *Servidor) cambiarPropio(w http.ResponseWriter, r *http.Request, hacia, nota string) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	err := producto.CambiarEstadoPropio(r.Context(), s.db, id, usuarioDe(r).ID, hacia, nota)
	switch {
	case errors.Is(err, producto.ErrNoEncontrado):
		responderError(w, http.StatusNotFound, "Producto no encontrado.")
	case errors.Is(err, producto.ErrTransicionInvalida):
		responderError(w, http.StatusConflict, "El producto no está en un estado que permita esta acción.")
	case err != nil:
		errorInterno(w, err)
	default:
		responderJSON(w, http.StatusOK, map[string]any{"id": id, "estado": hacia})
	}
}

// corregirProducto guarda los cambios de un producto devuelto y lo reenvía a revisión.
func (s *Servidor) corregirProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	usuarioID := usuarioDe(r).ID

	previa, err := producto.ImagenActual(r.Context(), s.db, id, usuarioID)
	if errors.Is(err, producto.ErrNoEncontrado) {
		responderError(w, http.StatusNotFound, "Producto no encontrado.")
		return
	}
	if err != nil {
		errorInterno(w, err)
		return
	}

	f, ok := leerFormulario(w, r, previa != "")
	if !ok {
		return
	}
	defer r.MultipartForm.RemoveAll()

	rutaPublica, rutaDisco, err := s.guardarImagen(f)
	if err != nil {
		errorInterno(w, err)
		return
	}

	reemplazada, err := producto.Actualizar(r.Context(), s.db, id, usuarioID, f.entrada, rutaPublica)
	if err != nil {
		if rutaDisco != "" {
			os.Remove(rutaDisco)
		}
		switch {
		case errors.Is(err, producto.ErrNoEncontrado):
			responderError(w, http.StatusNotFound, "Producto no encontrado.")
		case errors.Is(err, producto.ErrEstadoNoEditable):
			responderError(w, http.StatusConflict, "Solo se pueden corregir productos devueltos por la administración.")
		case errors.Is(err, producto.ErrCategoriaInexistente):
			responderErrores(w, producto.Errores{"categoriaId": "La categoría seleccionada no existe."})
		default:
			errorInterno(w, err)
		}
		return
	}

	// La imagen vieja se borra solo después de confirmar el cambio en la base.
	if reemplazada != "" {
		os.Remove(filepath.Join(s.dirUploads, strings.TrimPrefix(reemplazada, "/uploads/")))
	}
	responderJSON(w, http.StatusOK, map[string]any{"id": id, "estado": producto.EstadoPendiente})
}
