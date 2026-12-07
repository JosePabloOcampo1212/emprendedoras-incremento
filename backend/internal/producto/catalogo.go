package producto

// HU-03 Catálogo público. Desde la versión 1.1.0 se pagina (antes mostraba hasta 200).

import (
	"context"
	"database/sql"
)

// TamanoPagina es la cantidad de productos por página del catálogo.
const TamanoPagina = 24

// Pagina es una página del catálogo con el total para armar la navegación.
type Pagina struct {
	Productos    []Vista
	Total        int
	Numero       int
	TotalPaginas int
}

// ListarPublicados devuelve una página de productos publicados. Si categoriaID es 0,
// devuelve todas las categorías. numero empieza en 1.
func ListarPublicados(ctx context.Context, db *sql.DB, categoriaID int64, numero int) (Pagina, error) {
	if numero < 1 {
		numero = 1
	}
	pag := Pagina{Numero: numero}

	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM productos
		WHERE estado = $1 AND ($2 = 0 OR categoria_id = $2)`,
		EstadoPublicado, categoriaID,
	).Scan(&pag.Total); err != nil {
		return pag, err
	}
	pag.TotalPaginas = (pag.Total + TamanoPagina - 1) / TamanoPagina
	if pag.TotalPaginas == 0 {
		pag.TotalPaginas = 1
	}

	filas, err := db.QueryContext(ctx, consultaBase+`
		WHERE p.estado = $1
		  AND ($2 = 0 OR p.categoria_id = $2)
		ORDER BY p.actualizado DESC, p.id DESC
		LIMIT $3 OFFSET $4`, EstadoPublicado, categoriaID, TamanoPagina, (numero-1)*TamanoPagina)
	if err != nil {
		return pag, err
	}
	pag.Productos, err = escanear(filas)
	return pag, err
}
