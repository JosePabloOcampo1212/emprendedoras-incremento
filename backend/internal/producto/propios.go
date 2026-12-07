package producto

// HU-04 Archivar y restaurar, y HU-05 Corregir un producto devuelto (versión 1.1.0).
// Son acciones de la emprendedora dueña del producto.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// ErrEstadoNoEditable indica que el producto no está devuelto (borrador) y no se puede editar.
var ErrEstadoNoEditable = errors.New("solo se pueden corregir productos devueltos")

// leerPropio bloquea la fila y devuelve el estado y la imagen actual. Si el producto
// no existe o es de otra persona devuelve ErrNoEncontrado, para no revelar que existe.
func leerPropio(ctx context.Context, tx *sql.Tx, productoID, usuarioID int64) (estado, imagen string, err error) {
	var dueno int64
	err = tx.QueryRowContext(ctx,
		`SELECT estado, usuario_id, COALESCE(imagen_ruta, '') FROM productos WHERE id = $1 FOR UPDATE`, productoID,
	).Scan(&estado, &dueno, &imagen)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && dueno != usuarioID) {
		return "", "", ErrNoEncontrado
	}
	return estado, imagen, err
}

func registrarHistorial(ctx context.Context, tx *sql.Tx, productoID int64, antes, nuevo string, usuarioID int64, nota string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO historial_estados (producto_id, estado_antes, estado_nuevo, usuario_id, nota)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))`,
		productoID, antes, nuevo, usuarioID, strings.TrimSpace(nota))
	return err
}

// CambiarEstadoPropio archiva (publicado -> archivado) o restaura (archivado -> pendiente)
// un producto de la emprendedora. Nunca borra datos.
func CambiarEstadoPropio(ctx context.Context, db *sql.DB, productoID, usuarioID int64, hacia, nota string) error {
	if hacia != EstadoArchivado && hacia != EstadoPendiente {
		return ErrTransicionInvalida
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	actual, _, err := leerPropio(ctx, tx, productoID, usuarioID)
	if err != nil {
		return err
	}
	// Restaurar solo aplica a productos archivados; un borrador se reenvía con Actualizar.
	if hacia == EstadoPendiente && actual != EstadoArchivado {
		return ErrTransicionInvalida
	}
	if !PuedeCambiar(actual, hacia) {
		return ErrTransicionInvalida
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE productos SET estado = $1, actualizado = now() WHERE id = $2`, hacia, productoID); err != nil {
		return err
	}
	if err := registrarHistorial(ctx, tx, productoID, actual, hacia, usuarioID, nota); err != nil {
		return err
	}
	return tx.Commit()
}

// ImagenActual devuelve la ruta pública de la imagen de un producto propio ("" si no tiene).
func ImagenActual(ctx context.Context, db *sql.DB, productoID, usuarioID int64) (string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	_, imagen, err := leerPropio(ctx, tx, productoID, usuarioID)
	return imagen, err
}

// Actualizar guarda la corrección de un producto devuelto y lo reenvía a revisión
// (borrador -> pendiente). Si imagenRuta es "", conserva la imagen anterior.
// Devuelve la ruta de la imagen reemplazada, para borrar el archivo viejo.
func Actualizar(ctx context.Context, db *sql.DB, productoID, usuarioID int64, e Entrada, imagenRuta string) (string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	actual, imagenAnterior, err := leerPropio(ctx, tx, productoID, usuarioID)
	if err != nil {
		return "", err
	}
	if actual != EstadoBorrador {
		return "", ErrEstadoNoEditable
	}

	var existe bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM categorias WHERE id = $1)`, e.CategoriaID).Scan(&existe); err != nil {
		return "", err
	}
	if !existe {
		return "", ErrCategoriaInexistente
	}

	reemplazada := ""
	if imagenRuta == "" {
		imagenRuta = imagenAnterior
	} else {
		reemplazada = imagenAnterior
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE productos
		SET categoria_id = $1, nombre = $2, descripcion = $3, precio = $4,
		    imagen_ruta = NULLIF($5, ''), imagen_alt = NULLIF($6, ''),
		    estado = $7, motivo_rechazo = NULL, actualizado = now()
		WHERE id = $8`,
		e.CategoriaID, e.Nombre, e.Descripcion, e.Precio, imagenRuta, e.ImagenAlt, EstadoPendiente, productoID,
	); err != nil {
		return "", err
	}
	if err := registrarHistorial(ctx, tx, productoID, actual, EstadoPendiente, usuarioID, "Corregido y reenviado"); err != nil {
		return "", err
	}
	return reemplazada, tx.Commit()
}
