package httpapi

// Pruebas de integración de la versión 1.1.0: HU-04 (archivar y restaurar),
// HU-05 (corregir un producto devuelto) y paginación del catálogo.

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strconv"
	"testing"
)

func accionPropia(t *testing.T, c *http.Client, url string, id int64, accion string) int {
	t.Helper()
	resp, err := c.Post(url+"/api/productos/"+strconv.FormatInt(id, 10)+"/"+accion, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func corregir(t *testing.T, c *http.Client, url string, id int64, f formulario) (int, map[string]any) {
	t.Helper()
	var cuerpo bytes.Buffer
	mw := multipart.NewWriter(&cuerpo)
	for k, v := range f.campos {
		mw.WriteField(k, v)
	}
	if f.imagen != nil {
		parte, _ := mw.CreateFormFile("imagen", "foto.png")
		parte.Write(f.imagen)
	}
	mw.Close()
	req, _ := http.NewRequest(http.MethodPut, url+"/api/productos/"+strconv.FormatInt(id, 10), &cuerpo)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var datos map[string]any
	json.NewDecoder(resp.Body).Decode(&datos)
	return resp.StatusCode, datos
}

// crea un producto de emprendedora1 y lo deja publicado
func crearPublicado(t *testing.T, url string) int64 {
	t.Helper()
	id := crearPendiente(t, url)
	adm := clienteLogueado(t, url, "admin@asociacion.test")
	if e, _ := revisar(t, adm, url, id, "aprobar", ""); e != http.StatusOK {
		t.Fatalf("no se pudo aprobar: %d", e)
	}
	return id
}

func enCatalogo(t *testing.T, url string, id int64) bool {
	t.Helper()
	_, lista := pedirCatalogo(t, url, "")
	for _, p := range lista {
		if int64(p["id"].(float64)) == id {
			return true
		}
	}
	return false
}

func contarHistorial(t *testing.T, s *Servidor, id int64) int {
	t.Helper()
	var n int
	s.db.QueryRow(`SELECT count(*) FROM historial_estados WHERE producto_id = $1`, id).Scan(&n)
	return n
}

// CP-22 (HU-04 CA1): archivar saca el producto del catálogo sin borrarlo.
func TestArchivar_SaleDelCatalogoSinBorrarse(t *testing.T) {
	s, ts := nuevoEntorno(t)
	id := crearPublicado(t, ts.URL)
	emp := clienteLogueado(t, ts.URL, "emprendedora1@asociacion.test")

	if e := accionPropia(t, emp, ts.URL, id, "archivar"); e != http.StatusOK {
		t.Fatalf("archivar: estado %d", e)
	}
	if enCatalogo(t, ts.URL, id) {
		t.Fatal("un producto archivado no debe aparecer en el catálogo")
	}
	if estado, _ := estadoDe(t, s, id); estado != "archivado" {
		t.Fatalf("estado %q, se esperaba archivado", estado)
	}
	if n := contarHistorial(t, s, id); n != 3 { // registro, aprobación y archivo
		t.Fatalf("historial con %d entradas, se esperaban 3", n)
	}
}

// CP-23 (HU-04 CA2): restaurar devuelve el producto a revisión.
func TestRestaurar_VuelveARevision(t *testing.T) {
	s, ts := nuevoEntorno(t)
	id := crearPublicado(t, ts.URL)
	emp := clienteLogueado(t, ts.URL, "emprendedora1@asociacion.test")
	accionPropia(t, emp, ts.URL, id, "archivar")

	if e := accionPropia(t, emp, ts.URL, id, "restaurar"); e != http.StatusOK {
		t.Fatalf("restaurar: estado %d", e)
	}
	if estado, _ := estadoDe(t, s, id); estado != "pendiente" {
		t.Fatalf("estado %q, se esperaba pendiente", estado)
	}
	adm := clienteLogueado(t, ts.URL, "admin@asociacion.test")
	_, lista := pendientes(t, adm, ts.URL)
	encontrado := false
	for _, p := range lista {
		if int64(p["id"].(float64)) == id {
			encontrado = true
		}
	}
	if !encontrado {
		t.Fatal("el producto restaurado debe volver a la lista de pendientes")
	}
}

// CP-24 (HU-04 seguridad): solo la dueña archiva; transiciones inválidas dan 409.
func TestArchivar_PermisosYTransiciones(t *testing.T) {
	_, ts := nuevoEntorno(t)
	id := crearPublicado(t, ts.URL)
	otra := clienteLogueado(t, ts.URL, "emprendedora2@asociacion.test")
	if e := accionPropia(t, otra, ts.URL, id, "archivar"); e != http.StatusNotFound {
		t.Fatalf("otra emprendedora: estado %d, se esperaba 404", e)
	}
	adm := clienteLogueado(t, ts.URL, "admin@asociacion.test")
	if e := accionPropia(t, adm, ts.URL, id, "archivar"); e != http.StatusForbidden {
		t.Fatalf("administradora: estado %d, se esperaba 403", e)
	}
	emp := clienteLogueado(t, ts.URL, "emprendedora1@asociacion.test")
	if e := accionPropia(t, emp, ts.URL, id, "restaurar"); e != http.StatusConflict {
		t.Fatalf("restaurar un publicado: estado %d, se esperaba 409", e)
	}
	pendiente := crearPendiente(t, ts.URL)
	if e := accionPropia(t, emp, ts.URL, pendiente, "archivar"); e != http.StatusConflict {
		t.Fatalf("archivar un pendiente: estado %d, se esperaba 409", e)
	}
}

// CP-25 (HU-05 CA1 y CA2): corregir un devuelto lo reenvía a revisión y limpia el motivo.
func TestCorregir_DevueltoVuelveAPendiente(t *testing.T) {
	s, ts := nuevoEntorno(t)
	id := crearPendiente(t, ts.URL)
	adm := clienteLogueado(t, ts.URL, "admin@asociacion.test")
	revisar(t, adm, ts.URL, id, "rechazar", "La foto no corresponde al producto.")

	emp := clienteLogueado(t, ts.URL, "emprendedora1@asociacion.test")
	campos := camposValidos()
	campos["nombre"] = "Café de altura corregido"
	e, datos := corregir(t, emp, ts.URL, id, formulario{campos: campos, imagen: pngDePrueba(t)})
	if e != http.StatusOK {
		t.Fatalf("corregir: estado %d %v", e, datos)
	}
	estado, motivo := estadoDe(t, s, id)
	if estado != "pendiente" || motivo != "" {
		t.Fatalf("estado %q motivo %q; se esperaba pendiente sin motivo", estado, motivo)
	}
	var nombre string
	s.db.QueryRow(`SELECT nombre FROM productos WHERE id = $1`, id).Scan(&nombre)
	if nombre != "Café de altura corregido" {
		t.Fatalf("no se guardó la corrección: %q", nombre)
	}
}

// CP-26 (HU-05 CA3): la corrección se valida igual que el registro y no guarda si hay errores.
func TestCorregir_InvalidoNoGuarda(t *testing.T) {
	s, ts := nuevoEntorno(t)
	id := crearPendiente(t, ts.URL)
	adm := clienteLogueado(t, ts.URL, "admin@asociacion.test")
	revisar(t, adm, ts.URL, id, "rechazar", "Falta indicar el tamaño del producto.")

	emp := clienteLogueado(t, ts.URL, "emprendedora1@asociacion.test")
	campos := camposValidos()
	campos["precio"] = "-5"
	e, datos := corregir(t, emp, ts.URL, id, formulario{campos: campos})
	if e != http.StatusUnprocessableEntity {
		t.Fatalf("estado %d, se esperaba 422", e)
	}
	if errs, _ := datos["errores"].(map[string]any); errs["precio"] == nil {
		t.Fatalf("falta el error del precio: %v", datos)
	}
	if estado, _ := estadoDe(t, s, id); estado != "borrador" {
		t.Fatalf("estado %q, debía seguir en borrador", estado)
	}
}

// CP-27 (HU-05 seguridad): solo se corrigen productos propios y devueltos.
func TestCorregir_PermisosYEstado(t *testing.T) {
	_, ts := nuevoEntorno(t)
	id := crearPendiente(t, ts.URL)
	emp := clienteLogueado(t, ts.URL, "emprendedora1@asociacion.test")
	if e, _ := corregir(t, emp, ts.URL, id, formulario{campos: camposValidos()}); e != http.StatusConflict {
		t.Fatalf("corregir un pendiente: estado %d, se esperaba 409", e)
	}
	otra := clienteLogueado(t, ts.URL, "emprendedora2@asociacion.test")
	if e, _ := corregir(t, otra, ts.URL, id, formulario{campos: camposValidos()}); e != http.StatusNotFound {
		t.Fatalf("otra emprendedora: estado %d, se esperaba 404", e)
	}
}

// CP-28 (paginación): el catálogo devuelve páginas de 24 y la navegación en cabeceras.
func TestCatalogo_Paginacion(t *testing.T) {
	s, ts := nuevoEntorno(t)
	var antes int
	s.db.QueryRow(`SELECT count(*) FROM productos WHERE estado = 'publicado'`).Scan(&antes)
	_, err := s.db.Exec(`
		INSERT INTO productos (usuario_id, categoria_id, nombre, descripcion, precio, estado)
		SELECT (SELECT id FROM usuarios WHERE correo = 'emprendedora1@asociacion.test'),
		       (SELECT id FROM categorias ORDER BY id LIMIT 1),
		       'Producto sintético ' || g, 'Descripción sintética para paginación.', 1000 + g, 'publicado'
		FROM generate_series(1, 50) AS g`)
	if err != nil {
		t.Fatal(err)
	}
	total := antes + 50
	paginas := (total + 23) / 24

	resp, lista := pedirCatalogo(t, ts.URL, "")
	if len(lista) != 24 {
		t.Fatalf("la primera página tiene %d productos, se esperaban 24", len(lista))
	}
	if resp.Header.Get("X-Total-Productos") != strconv.Itoa(total) || resp.Header.Get("X-Total-Paginas") != strconv.Itoa(paginas) {
		t.Fatalf("cabeceras %q/%q, se esperaba %d/%d", resp.Header.Get("X-Total-Productos"),
			resp.Header.Get("X-Total-Paginas"), total, paginas)
	}
	_, ultima := pedirCatalogo(t, ts.URL, "?pagina="+strconv.Itoa(paginas))
	if len(ultima) != total-24*(paginas-1) {
		t.Fatalf("la última página tiene %d productos", len(ultima))
	}
	if r, _ := pedirCatalogo(t, ts.URL, "?pagina=0"); r.StatusCode != http.StatusBadRequest {
		t.Fatalf("página 0: estado %d, se esperaba 400", r.StatusCode)
	}
}
