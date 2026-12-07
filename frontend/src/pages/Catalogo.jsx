import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../api.js'
import Campo from '../components/Campo.jsx'
import { formatoPrecio } from '../formato.js'

// HU-03 Ver catálogo público.
// El filtro cambia la lista sin recargar la página y queda en la URL (?categoria=ID),
// así un enlace compartido abre el catálogo ya filtrado. Desde la versión 1.1.0 la lista
// se divide en páginas de 24 y la página también queda en la URL (?pagina=N).

export default function Catalogo() {
  const [parametros, setParametros] = useSearchParams()
  const categoriaId = parametros.get('categoria') ?? ''
  const pagina = Math.max(1, Number.parseInt(parametros.get('pagina') ?? '1', 10) || 1)
  const clave = `${categoriaId}|${pagina}`

  const [categorias, setCategorias] = useState([])
  // Resultado de la última consulta y el filtro al que corresponde.
  const [resultado, setResultado] = useState({ clave: null, lista: [], total: 0, totalPaginas: 1, error: '' })

  useEffect(() => {
    api.categorias().then(setCategorias).catch(() => {})
  }, [])

  useEffect(() => {
    // Si el filtro cambia antes de que llegue la respuesta, se cancela la petición vieja.
    const control = new AbortController()
    api
      .catalogo(categoriaId, control.signal, pagina)
      .then(({ lista, total, totalPaginas }) => setResultado({ clave, lista, total, totalPaginas, error: '' }))
      .catch((e) => {
        if (!control.signal.aborted) setResultado({ clave, lista: [], total: 0, totalPaginas: 1, error: e.message })
      })
    return () => control.abort()
  }, [categoriaId, pagina, clave])

  const listo = resultado.clave === clave
  const productos = listo && !resultado.error ? resultado.lista : null
  const error = listo ? resultado.error : ''
  const { total, totalPaginas } = resultado

  // Al cambiar de categoría se vuelve a la primera página.
  const cambiarCategoria = (e) => {
    const valor = e.target.value
    setParametros(valor ? { categoria: valor } : {})
  }

  const irAPagina = (n) => {
    const nuevos = {}
    if (categoriaId) nuevos.categoria = categoriaId
    if (n > 1) nuevos.pagina = String(n)
    setParametros(nuevos)
    window.scrollTo?.(0, 0)
  }

  const nombreCategoria = categorias.find((c) => String(c.id) === categoriaId)?.nombre

  return (
    <>
      <h1>Catálogo de productos</h1>
      <p className="texto-suave">Productos hechos por las emprendedoras de la asociación.</p>

      <div className="filtros">
        <Campo como="select" etiqueta="Filtrar por categoría" name="categoria" value={categoriaId} onChange={cambiarCategoria}>
          <option value="">Todas las categorías</option>
          {categorias.map((c) => (
            <option key={c.id} value={c.id}>
              {c.nombre}
            </option>
          ))}
        </Campo>
      </div>

      {/* Anuncia el resultado del filtro a lectores de pantalla */}
      <p role="status" className="texto-suave" aria-live="polite">
        {productos === null
          ? 'Cargando productos…'
          : `${total} ${total === 1 ? 'producto' : 'productos'}${nombreCategoria ? ` en ${nombreCategoria}` : ''}${
              totalPaginas > 1 ? `, página ${pagina} de ${totalPaginas}` : ''
            }`}
      </p>

      {error && (
        <p className="alerta" role="alert">
          {error}
        </p>
      )}

      {productos?.length === 0 && <p>No hay productos publicados en esta categoría por ahora.</p>}

      {productos?.length > 0 && (
        <ul className="catalogo">
          {productos.map((p) => (
            <li key={p.id} className="tarjeta producto">
              {p.imagenUrl ? (
                <img src={p.imagenUrl} alt={p.imagenAlt} loading="lazy" width="320" height="240" />
              ) : (
                <div className="sin-imagen" aria-hidden="true">
                  {p.categoria}
                </div>
              )}
              <h2>{p.nombre}</h2>
              <p className="texto-suave negocio">{p.negocio}</p>
              <p>{p.descripcion}</p>
              <p className="precio">{formatoPrecio(p.precio)}</p>
            </li>
          ))}
        </ul>
      )}

      {productos && totalPaginas > 1 && (
        <nav className="paginacion" aria-label="Páginas del catálogo">
          <button type="button" className="boton secundario" onClick={() => irAPagina(pagina - 1)} disabled={pagina <= 1}>
            Anterior
          </button>
          <span>
            Página {pagina} de {totalPaginas}
          </span>
          <button
            type="button"
            className="boton secundario"
            onClick={() => irAPagina(pagina + 1)}
            disabled={pagina >= totalPaginas}
          >
            Siguiente
          </button>
        </nav>
      )}
    </>
  )
}
