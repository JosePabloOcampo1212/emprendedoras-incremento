import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi } from 'vitest'
import { ErrorApi, api } from '../api.js'
import MisProductos from './MisProductos.jsx'

vi.mock('../sesion/useSesion.js', async (original) => ({
  ...(await original()),
  useSesion: () => ({ usuario: { rol: 'emprendedora', negocio: 'Dulces de la Abuela' } }),
}))

const productoDevuelto = {
  id: 7,
  nombre: 'Cajeta de coco',
  descripcion: 'Cajeta artesanal de coco.',
  categoria: 'Alimentos',
  categoriaId: 1,
  precio: 3000,
  imagenUrl: '/uploads/coco.png',
  imagenAlt: 'Caja de cajetas de coco',
  estado: 'borrador',
  motivoRechazo: 'Falta indicar el tamaño de la caja.',
}

const productoPublicado = { id: 8, nombre: 'Bufanda tejida', categoria: 'Textiles', categoriaId: 2, precio: 12000, estado: 'publicado' }
const productoArchivado = { id: 9, nombre: 'Jabón de avena', categoria: 'Cosméticos', categoriaId: 3, precio: 1500, estado: 'archivado' }

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'categorias').mockResolvedValue([
    { id: 1, nombre: 'Alimentos' },
    { id: 2, nombre: 'Textiles' },
  ])
  vi.spyOn(api, 'misProductos').mockResolvedValue([productoDevuelto])
})

async function llenarValido() {
  await userEvent.type(screen.getByLabelText(/Nombre del producto/), 'Mermelada de mora')
  await userEvent.type(screen.getByLabelText(/^Descripción/), 'Frasco de 250 g sin preservantes.')
  await userEvent.type(screen.getByLabelText(/Precio/), '2800')
  await userEvent.selectOptions(screen.getByLabelText(/Categoría/), '1')
}

describe('Mis productos (HU-01)', () => {
  it('muestra los productos y el motivo de devolución', async () => {
    render(<MisProductos />)
    const item = await screen.findByText('Cajeta de coco')
    const tarjeta = item.closest('li')
    expect(within(tarjeta).getByText('Devuelto para corregir')).toBeInTheDocument()
    expect(within(tarjeta).getByText(/Falta indicar el tamaño/)).toBeInTheDocument()
  })

  it('CA1: con campos vacíos muestra errores junto a cada campo y no envía', async () => {
    const crear = vi.spyOn(api, 'crearProducto')
    render(<MisProductos />)
    await userEvent.click(screen.getByRole('button', { name: 'Enviar a revisión' }))

    expect(screen.getByLabelText(/Nombre del producto/)).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByLabelText(/Precio/)).toHaveAccessibleDescription(/El precio debe ser un número mayor que cero/)
    expect(screen.getByLabelText(/Nombre del producto/)).toHaveFocus()
    expect(crear).not.toHaveBeenCalled()
  })

  it('CA2: con datos válidos envía el formulario y confirma', async () => {
    const crear = vi.spyOn(api, 'crearProducto').mockResolvedValue({ id: 10, estado: 'pendiente' })
    render(<MisProductos />)
    await screen.findByRole('option', { name: 'Alimentos' })
    await llenarValido()
    await userEvent.click(screen.getByRole('button', { name: 'Enviar a revisión' }))

    expect(crear).toHaveBeenCalledTimes(1)
    const fd = crear.mock.calls[0][0]
    expect(fd.get('nombre')).toBe('Mermelada de mora')
    expect(fd.get('precio')).toBe('2800')
    expect(fd.get('categoriaId')).toBe('1')
    expect(await screen.findByRole('status')).toHaveTextContent('Producto enviado a revisión')
  })

  it('CA3: al elegir imagen pide el texto alternativo', async () => {
    render(<MisProductos />)
    expect(screen.queryByLabelText(/Descripción de la imagen/)).not.toBeInTheDocument()

    const png = new File(['x'], 'foto.png', { type: 'image/png' })
    await userEvent.upload(screen.getByLabelText(/Imagen/), png)
    expect(screen.getByLabelText(/Descripción de la imagen/)).toBeRequired()
  })

  it('muestra los errores por campo que devuelve la API', async () => {
    vi.spyOn(api, 'crearProducto').mockImplementation(async () => {
      throw new ErrorApi('Revise los campos marcados.', 422, { categoriaId: 'La categoría seleccionada no existe.' })
    })
    render(<MisProductos />)
    await screen.findByRole('option', { name: 'Alimentos' })
    await llenarValido()
    await userEvent.click(screen.getByRole('button', { name: 'Enviar a revisión' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Revise los campos marcados.')
    expect(screen.getByLabelText(/Categoría/)).toHaveAccessibleDescription('La categoría seleccionada no existe.')
  })
})

describe('Mis productos: archivar, restaurar y corregir (v1.1.0)', () => {
  beforeEach(() => {
    api.misProductos.mockResolvedValue([productoDevuelto, productoPublicado, productoArchivado])
  })

  it('HU-04 CA1: archivar un publicado llama a la API y lo anuncia', async () => {
    const archivar = vi.spyOn(api, 'archivar').mockResolvedValue({ id: 8, estado: 'archivado' })
    render(<MisProductos />)
    await userEvent.click(await screen.findByRole('button', { name: 'Archivar Bufanda tejida' }))
    expect(archivar).toHaveBeenCalledWith(8)
    expect(await screen.findByRole('status')).toHaveTextContent('se archivó y ya no aparece en el catálogo')
  })

  it('HU-04 CA2: restaurar un archivado lo devuelve a revisión', async () => {
    const restaurar = vi.spyOn(api, 'restaurar').mockResolvedValue({ id: 9, estado: 'pendiente' })
    render(<MisProductos />)
    await userEvent.click(await screen.findByRole('button', { name: 'Restaurar Jabón de avena' }))
    expect(restaurar).toHaveBeenCalledWith(9)
    expect(await screen.findByRole('status')).toHaveTextContent('volvió a revisión')
  })

  it('cada estado muestra solo su acción', async () => {
    render(<MisProductos />)
    await screen.findByText('Cajeta de coco')
    expect(screen.queryByRole('button', { name: 'Archivar Cajeta de coco' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Corregir Bufanda tejida' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Restaurar Bufanda tejida' })).not.toBeInTheDocument()
  })

  it('HU-05 CA1: corregir carga los datos y el motivo, y lleva el foco al formulario', async () => {
    render(<MisProductos />)
    await screen.findByRole('option', { name: 'Alimentos' })
    await userEvent.click(await screen.findByRole('button', { name: 'Corregir Cajeta de coco' }))

    expect(screen.getByRole('heading', { name: 'Corregir producto devuelto' })).toBeInTheDocument()
    expect(screen.getByLabelText(/Nombre del producto/)).toHaveValue('Cajeta de coco')
    expect(screen.getByLabelText(/Descripción de la imagen/)).toHaveValue('Caja de cajetas de coco')
    await vi.waitFor(() => expect(screen.getByLabelText(/Nombre del producto/)).toHaveFocus())
  })

  it('HU-05 CA2: guardar envía la corrección con el id y vuelve al registro', async () => {
    const corregir = vi.spyOn(api, 'corregirProducto').mockResolvedValue({ id: 7, estado: 'pendiente' })
    render(<MisProductos />)
    await screen.findByRole('option', { name: 'Alimentos' })
    await userEvent.click(await screen.findByRole('button', { name: 'Corregir Cajeta de coco' }))
    await vi.waitFor(() => expect(screen.getByLabelText(/Nombre del producto/)).toHaveFocus())
    await userEvent.type(screen.getByLabelText(/^Descripción$|^Descripción \*/), ' Caja de 12 unidades.')
    await userEvent.click(screen.getByRole('button', { name: 'Guardar y reenviar a revisión' }))

    expect(corregir).toHaveBeenCalledTimes(1)
    expect(corregir.mock.calls[0][0]).toBe(7)
    expect(corregir.mock.calls[0][1].get('descripcion')).toBe('Cajeta artesanal de coco. Caja de 12 unidades.')
    expect(await screen.findByRole('status')).toHaveTextContent('se corrigió y volvió a revisión')
    expect(screen.getByRole('heading', { name: 'Registrar un producto' })).toBeInTheDocument()
  })

  it('HU-05 CA3: si se borra el texto alternativo de la imagen actual, no envía', async () => {
    const corregir = vi.spyOn(api, 'corregirProducto')
    render(<MisProductos />)
    await screen.findByRole('option', { name: 'Alimentos' })
    await userEvent.click(await screen.findByRole('button', { name: 'Corregir Cajeta de coco' }))
    await userEvent.clear(screen.getByLabelText(/Descripción de la imagen/))
    await userEvent.click(screen.getByRole('button', { name: 'Guardar y reenviar a revisión' }))

    expect(screen.getByLabelText(/Descripción de la imagen/)).toHaveAttribute('aria-invalid', 'true')
    expect(corregir).not.toHaveBeenCalled()
  })
})
