package httpapi

// HU-01 Registrar producto (rol emprendedora). En la versión 1.1.0 la lectura del
// formulario se separó para reutilizarla al corregir un producto devuelto (HU-05).

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JosePabloOcampo1212/emprendedoras-incremento/backend/internal/producto"
)

// Tamaño máximo de toda la petición: imagen de 2 MB + campos de texto.
const maxCuerpoProducto = producto.ImagenMaxBytes + 512*1024

// formularioProducto es lo que se leyó y validó del formulario multipart.
type formularioProducto struct {
	entrada     producto.Entrada
	contenido   []byte
	extension   string
	tieneImagen bool
}

// leerFormulario lee y valida el formulario de producto. imagenPrevia indica si el
// producto ya tiene una imagen guardada (al corregir uno devuelto), porque en ese caso
// el texto alternativo sigue siendo obligatorio aunque no se suba una imagen nueva.
// Si hay errores ya respondió y devuelve ok=false.
func leerFormulario(w http.ResponseWriter, r *http.Request, imagenPrevia bool) (f formularioProducto, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCuerpoProducto)
	if err := r.ParseMultipartForm(maxCuerpoProducto); err != nil {
		var demasiado *http.MaxBytesError
		if errors.As(err, &demasiado) {
			responderErrores(w, producto.Errores{"imagen": "La imagen no puede pesar más de 2 MB."})
			return f, false
		}
		responderError(w, http.StatusBadRequest, "Datos inválidos.")
		return f, false
	}

	errs := producto.Errores{}

	precio, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("precio")), 10, 64)
	if err != nil {
		precio = 0 // la validación lo reporta como precio inválido
	}
	categoriaID, _ := strconv.ParseInt(r.FormValue("categoriaId"), 10, 64)

	f.entrada = producto.Entrada{
		Nombre:      r.FormValue("nombre"),
		Descripcion: r.FormValue("descripcion"),
		Precio:      precio,
		CategoriaID: categoriaID,
		ImagenAlt:   r.FormValue("imagenAlt"),
	}
	f.entrada.Normalizar()

	// Imagen opcional: se revisa el tipo real leyendo sus primeros bytes.
	archivo, cabecera, err := r.FormFile("imagen")
	f.tieneImagen = err == nil
	if f.tieneImagen {
		defer archivo.Close()
		f.contenido, err = io.ReadAll(archivo)
		if err != nil {
			errorInterno(w, err)
			return f, false
		}
		tipo := http.DetectContentType(f.contenido)
		if msg := producto.ValidarImagen(tipo, cabecera.Size); msg != "" {
			errs["imagen"] = msg
		}
		f.extension = map[string]string{"image/jpeg": ".jpg", "image/png": ".png"}[tipo]
	}

	for campo, msg := range producto.Validar(f.entrada, f.tieneImagen || imagenPrevia) {
		errs[campo] = msg
	}
	if !errs.Vacio() {
		responderErrores(w, errs)
		return f, false
	}
	return f, true
}

// guardarImagen escribe la imagen con un nombre aleatorio: no se usa el nombre original
// (evita rutas maliciosas y no expone datos de la persona que subió la imagen).
func (s *Servidor) guardarImagen(f formularioProducto) (rutaPublica, rutaDisco string, err error) {
	if !f.tieneImagen {
		return "", "", nil
	}
	nombre := nombreAleatorio() + f.extension
	rutaDisco = filepath.Join(s.dirUploads, nombre)
	if err := os.MkdirAll(s.dirUploads, 0o755); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(rutaDisco, f.contenido, 0o644); err != nil {
		return "", "", err
	}
	return "/uploads/" + nombre, rutaDisco, nil
}

func (s *Servidor) crearProducto(w http.ResponseWriter, r *http.Request) {
	f, ok := leerFormulario(w, r, false)
	if !ok {
		return
	}
	defer r.MultipartForm.RemoveAll()

	rutaPublica, rutaDisco, err := s.guardarImagen(f)
	if err != nil {
		errorInterno(w, err)
		return
	}

	id, err := producto.Crear(r.Context(), s.db, usuarioDe(r).ID, f.entrada, rutaPublica)
	if err != nil {
		if rutaDisco != "" {
			os.Remove(rutaDisco) // no dejar imágenes huérfanas
		}
		if errors.Is(err, producto.ErrCategoriaInexistente) {
			responderErrores(w, producto.Errores{"categoriaId": "La categoría seleccionada no existe."})
			return
		}
		errorInterno(w, err)
		return
	}

	responderJSON(w, http.StatusCreated, map[string]any{"id": id, "estado": producto.EstadoPendiente})
}

func (s *Servidor) misProductos(w http.ResponseWriter, r *http.Request) {
	lista, err := producto.ListarDeUsuario(r.Context(), s.db, usuarioDe(r).ID)
	if err != nil {
		errorInterno(w, err)
		return
	}
	responderJSON(w, http.StatusOK, lista)
}

// responderErrores devuelve 422 con un mensaje general y los errores por campo.
func responderErrores(w http.ResponseWriter, errs producto.Errores) {
	responderJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"error":   "Revise los campos marcados.",
		"errores": errs,
	})
}

func nombreAleatorio() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
