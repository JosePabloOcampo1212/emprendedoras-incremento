// Cliente HTTP mínimo para la API.
// Todas las peticiones envían la cookie de sesión (credentials: 'same-origin').

export class ErrorApi extends Error {
  constructor(mensaje, estado, errores = null) {
    super(mensaje)
    this.estado = estado
    this.errores = errores // errores por campo, cuando la API los devuelve
  }
}

async function pedir(ruta, { metodo = 'GET', cuerpo, formulario, signal, conCabeceras = false } = {}) {
  const opciones = { method: metodo, credentials: 'same-origin', headers: {}, signal }

  if (formulario) {
    opciones.body = formulario // FormData: el navegador pone el Content-Type
  } else if (cuerpo !== undefined) {
    opciones.headers['Content-Type'] = 'application/json'
    opciones.body = JSON.stringify(cuerpo)
  }

  let resp
  try {
    resp = await fetch(ruta, opciones)
  } catch (err) {
    if (err.name === 'AbortError') throw err // petición cancelada a propósito
    throw new ErrorApi('No se pudo conectar con el servidor.', 0)
  }

  if (resp.status === 204) return null

  const datos = await resp.json().catch(() => null)
  if (!resp.ok) {
    throw new ErrorApi(datos?.error ?? 'Ocurrió un error.', resp.status, datos?.errores ?? null)
  }
  return conCabeceras ? { datos, cabeceras: resp.headers } : datos
}

export const api = {
  iniciarSesion: (correo, clave) => pedir('/api/sesion', { metodo: 'POST', cuerpo: { correo, clave } }),
  sesionActual: () => pedir('/api/sesion'),
  cerrarSesion: () => pedir('/api/sesion', { metodo: 'DELETE' }),
  categorias: () => pedir('/api/categorias'),

  // HU-01
  crearProducto: (formulario) => pedir('/api/productos', { metodo: 'POST', formulario }),
  misProductos: () => pedir('/api/mis-productos'),

  // HU-02
  pendientes: () => pedir('/api/admin/pendientes'),
  aprobar: (id) => pedir(`/api/admin/productos/${id}/aprobar`, { metodo: 'POST', cuerpo: {} }),
  rechazar: (id, motivo) => pedir(`/api/admin/productos/${id}/rechazar`, { metodo: 'POST', cuerpo: { motivo } }),

  // HU-04 y HU-05 (versión 1.1.0)
  archivar: (id) => pedir(`/api/productos/${id}/archivar`, { metodo: 'POST', cuerpo: {} }),
  restaurar: (id) => pedir(`/api/productos/${id}/restaurar`, { metodo: 'POST', cuerpo: {} }),
  corregirProducto: (id, formulario) => pedir(`/api/productos/${id}`, { metodo: 'PUT', formulario }),

  // HU-03. Desde la versión 1.1.0 el catálogo viene por páginas; el total va en cabeceras.
  catalogo: async (categoriaId, signal, pagina = 1) => {
    const q = new URLSearchParams()
    if (categoriaId) q.set('categoria', categoriaId)
    if (pagina > 1) q.set('pagina', pagina)
    const texto = q.toString()
    const { datos, cabeceras } = await pedir(`/api/catalogo${texto ? `?${texto}` : ''}`, { signal, conCabeceras: true })
    return {
      lista: datos,
      total: Number(cabeceras.get('X-Total-Productos') ?? datos.length),
      totalPaginas: Number(cabeceras.get('X-Total-Paginas') ?? 1),
    }
  },
}
