import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { vi } from 'vitest'
import { api } from '../api.js'
import Catalogo from './Catalogo.jsx'

const todos = [
  { id: 1, nombre: 'Cajeta de leche', negocio: 'Dulces de la Abuela', categoria: 'Alimentos', categoriaId: 1, precio: 3500, descripcion: 'Caja de 12.' },
  { id: 2, nombre: 'Bufanda tejida', negocio: 'Tejidos Montaña Verde', categoria: 'Textiles', categoriaId: 4, precio: 12000, descripcion: 'Lana.', imagenUrl: '/uploads/a.png', imagenAlt: 'Bufanda color tierra doblada' },
]

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'categorias').mockResolvedValue([
    { id: 1, nombre: 'Alimentos' },
    { id: 4, nombre: 'Textiles' },
  ])
  vi.spyOn(api, 'catalogo').mockImplementation(async (cat) => {
    const lista = cat ? todos.filter((p) => String(p.categoriaId) === cat) : todos
    return { lista, total: lista.length, totalPaginas: 1 }
  })
})

const renderizar = (ruta = '/') =>
  render(
    <MemoryRouter initialEntries={[ruta]}>
      <Catalogo />
    </MemoryRouter>,
  )

describe('Catálogo (HU-03)', () => {
  it('CA1: muestra los productos con precio en colones', async () => {
    renderizar()
    expect(await screen.findByRole('heading', { name: 'Cajeta de leche' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Bufanda tejida' })).toBeInTheDocument()
    expect(screen.getByText(/3\s?500/)).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('2 productos')
  })

  it('las imágenes tienen texto alternativo', async () => {
    renderizar()
    expect(await screen.findByRole('img', { name: 'Bufanda color tierra doblada' })).toBeInTheDocument()
  })

  it('CA2: el filtro cambia la lista sin recargar y lo anuncia', async () => {
    renderizar()
    await screen.findByRole('option', { name: 'Textiles' })
    await userEvent.selectOptions(screen.getByLabelText('Filtrar por categoría'), '4')

    expect(api.catalogo).toHaveBeenLastCalledWith('4', expect.any(AbortSignal), 1)
    expect(await screen.findByRole('status')).toHaveTextContent('1 producto en Textiles')
    expect(screen.queryByRole('heading', { name: 'Cajeta de leche' })).not.toBeInTheDocument()
  })

  it('respeta el filtro que viene en la URL', async () => {
    renderizar('/?categoria=1')
    expect(await screen.findByRole('heading', { name: 'Cajeta de leche' })).toBeInTheDocument()
    expect(api.catalogo).toHaveBeenCalledWith('1', expect.any(AbortSignal), 1)
  })

  it('categoría sin productos muestra un mensaje', async () => {
    api.catalogo.mockResolvedValue({ lista: [], total: 0, totalPaginas: 1 })
    renderizar()
    expect(await screen.findByText(/No hay productos publicados/)).toBeInTheDocument()
  })

  it('paginación (v1.1.0): muestra la página en la URL y navega a la siguiente', async () => {
    api.catalogo.mockImplementation(async (_cat, _signal, pagina) => ({
      lista: pagina === 2 ? [todos[1]] : [todos[0]],
      total: 25,
      totalPaginas: 2,
    }))
    renderizar()
    expect(await screen.findByRole('status')).toHaveTextContent('25 productos, página 1 de 2')
    expect(screen.getByRole('button', { name: 'Anterior' })).toBeDisabled()

    await userEvent.click(screen.getByRole('button', { name: 'Siguiente' }))
    expect(api.catalogo).toHaveBeenLastCalledWith('', expect.any(AbortSignal), 2)
    expect(await screen.findByRole('heading', { name: 'Bufanda tejida' })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('página 2 de 2')
  })

  it('paginación (v1.1.0): con una sola página no muestra la navegación', async () => {
    renderizar()
    await screen.findByRole('heading', { name: 'Cajeta de leche' })
    expect(screen.queryByRole('navigation', { name: 'Páginas del catálogo' })).not.toBeInTheDocument()
  })
})
