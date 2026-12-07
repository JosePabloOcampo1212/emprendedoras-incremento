# Plataforma de la Asociación de Emprendedoras — versión 1.1.0

Proyectos No. 1 y No. 2 del curso 03637 Gestión de Sitios Web (UNED, III cuatrimestre 2026).
La versión 1.0.0 es el incremento del Proyecto 1; la 1.1.0 es la versión de cierre del Proyecto 2.

El sistema implementa el flujo completo de publicación de productos:
una emprendedora registra un producto, la administradora de la asociación lo
revisa y, si lo aprueba, el producto aparece en el catálogo público.
En la versión 1.1.0 se agregó archivar y restaurar productos (HU-04), corregir
productos devueltos (HU-05), paginación del catálogo y límite de intentos de
inicio de sesión. Los cambios están en `CHANGELOG.md`.

**Objetivo de la iteración:** al cierre de la iteración, una emprendedora puede
publicar un producto que, tras la aprobación de la administradora, queda visible
en el catálogo público.

## Tecnologías

| Parte | Tecnología |
|---|---|
| Backend | Go 1.24, biblioteca estándar `net/http`, driver `github.com/jackc/pgx/v5` |
| Base de datos | PostgreSQL 16 (en Docker) |
| Frontend | React 19 con Vite, React Router |
| Pruebas | `go test` (unitarias e integración), Vitest + Testing Library (componentes) |

## Requisitos

- Go 1.24 o superior
- Node.js 20 o superior
- Docker con Docker Compose (para PostgreSQL)

Si ya hay un PostgreSQL instalado, se puede usar ese en lugar de Docker
definiendo `DATABASE_URL` en el `.env`.

## Puesta en marcha

```bash
# 1. Configuración local
cp .env.example .env
#    Editar .env: poner claves inventadas en POSTGRES_PASSWORD y SEED_CLAVE

# 2. Base de datos
docker compose up -d   # PostgreSQL 16 en localhost:5432

# 3. Backend (terminal 1)
cd backend
go mod tidy            # descarga dependencias la primera vez
go run ./cmd/seed      # crea las tablas y carga datos sintéticos
go run ./cmd/server    # API en http://localhost:8080

# 4. Frontend (terminal 2)
cd frontend
npm install
npm run dev            # sitio en http://localhost:5173
```

En desarrollo, Vite redirige `/api` al backend, así que el sitio y la API
comparten origen y la cookie de sesión funciona sin configuración extra.

## Cuentas de prueba

Todas son ficticias y usan el dominio reservado `.test`. La clave de todas es
el valor de `SEED_CLAVE` en el `.env`.

| Correo | Rol |
|---|---|
| admin@asociacion.test | administradora |
| emprendedora1@asociacion.test | emprendedora |
| emprendedora2@asociacion.test | emprendedora |

## Pruebas

```bash
cd backend && go test -count=1 ./...                          # unitarias + integración (51 pruebas)
cd backend && go test -coverpkg=./internal/... -cover ./...   # con cobertura total
cd frontend && npm test                                       # componentes y accesibilidad (59 pruebas)
cd frontend && npm run test:cobertura                         # con cobertura
python3 pruebas/e2e/flujo.py                                  # punta a punta, 15 pasos (ver pruebas/e2e/README.md)
```

Las pruebas de integración necesitan PostgreSQL encendido. Cada prueba crea un
esquema temporal que se borra al terminar. Si la base no responde, esas pruebas
aparecen como omitidas (SKIP) en lugar de fallar.

## Respaldo y restauración

```bash
./scripts/respaldo.sh      # volcado comprimido de PostgreSQL + imágenes; conserva los últimos 7
./scripts/restaurar.sh     # restaura el respaldo indicado (ver ayuda del script)
```

## Rutas de la API agregadas en la versión 1.1.0

| Método y ruta | Rol | Uso |
|---|---|---|
| `POST /api/productos/{id}/archivar` | emprendedora dueña | Publicado → archivado |
| `POST /api/productos/{id}/restaurar` | emprendedora dueña | Archivado → pendiente |
| `PUT /api/productos/{id}` | emprendedora dueña | Corrige un devuelto y lo reenvía a revisión |
| `GET /api/catalogo?pagina=N` | pública | Página N (24 por página); total en `X-Total-Productos` y `X-Total-Paginas` |

## Datos

Todos los datos son ficticios. No se incluyen claves reales, respaldos de la base ni el
archivo `.env`.

