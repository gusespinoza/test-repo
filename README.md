# Angular + Go

Aplicación de venta de entradas compuesta por:

- Frontend Angular 20.
- API HTTP en Go.
- PostgreSQL para usuarios, eventos y reservas.
- Redis para revocación de tokens, limitación de intentos y retenciones temporales.
- Docker Compose para levantar PostgreSQL y Redis en desarrollo.

## Requisitos

Instala las siguientes herramientas antes de iniciar el proyecto:

| Herramienta | Versión recomendada | Comprobación |
|---|---:|---|
| Docker Desktop o Docker Engine con Compose | Versión reciente | `docker --version`; `docker compose version` |
| Go | 1.26 o superior | `go version` |
| Node.js | 20.19 o superior | `node --version` |
| npm | Compatible con Node.js | `npm --version` |
| PowerShell | Recomendado en Windows | `pwsh --version` |

No es necesario instalar PostgreSQL ni Redis directamente: Docker Compose los crea.

## Instalación

Desde la raíz del repositorio:

1. Copia el archivo de variables de entorno:

```powershell
Copy-Item .env.example .env
```

2. Abre `.env` y reemplaza el valor de ejemplo de `POSTGRES_PASSWORD` si lo deseas. Mantén esa contraseña también en `DATABASE_URL`. El archivo `.env.example` usa PostgreSQL en el puerto `5433` del host.

3. Inicia PostgreSQL y Redis:

```powershell
docker compose up -d
```

Comprueba el estado:

```powershell
docker compose ps
```

4. Descarga las dependencias de Go:

```powershell
Set-Location .\backend
go mod download
Set-Location ..
```

5. Instala las dependencias del frontend:

```powershell
Set-Location .\frontend
npm ci
Set-Location ..
```

## Inicializar la base de datos

Aplica los tres esquemas en este orden, desde la raíz del proyecto:

```powershell
Get-Content .\backend\internal\auth\repository\schema.sql | docker compose exec -T postgres psql -U tickets -d tickets_db
Get-Content .\backend\internal\events\repository\schema.sql | docker compose exec -T postgres psql -U tickets -d tickets_db
Get-Content .\backend\internal\bookings\repository\schema.sql | docker compose exec -T postgres psql -U tickets -d tickets_db
```

En una instalación nueva se pueden cargar eventos de ejemplo:

```powershell
Get-Content .\backend\seed_events.sql | docker compose exec -T postgres psql -U tickets -d tickets_db
```

Las cuentas no se crean con el esquema. Cuenta de prueba incluida en el entorno: `admin@test.com / password123`. Si no existe en tu base de datos, créala mediante el mecanismo administrativo previsto o inserta una cuenta con password bcrypt antes de iniciar.

## Levantar el proyecto

Abre dos terminales desde la raíz.

### Terminal 1: API Go

```powershell
Set-Location .\backend
go run .
```

El backend carga `../.env`, escucha en `http://localhost:8080` y ofrece `GET /api/health`.

### Terminal 2: Angular

```powershell
Set-Location .\frontend
npm start
```

Abre `http://localhost:4200`. Angular reenvía las rutas `/api` al backend.

### Detener los servicios

Detén Go y Angular con `Ctrl+C`. Para detener PostgreSQL y Redis:

```powershell
docker compose down
```

Los datos persisten en volúmenes de Docker. Para borrar también los datos locales:

```powershell
docker compose down -v
```

## Configuración

Variables soportadas por el backend:

| Variable | Obligatoria | Valor local recomendado |
|---|---|---|
| `DATABASE_URL` | Sí | `postgres://tickets:cris@localhost:5433/tickets_db?sslmode=disable` |
| `JWT_SECRET` | Sí | Una cadena aleatoria de al menos 32 bytes |
| `REDIS_ADDR` | No | `localhost:6379` |
| `REDIS_PASSWORD` | No | Vacía |
| `JWT_ISSUER` | No | `angular-go-starter` |
| `PORT` | No | `8080` |

Las variables `POSTGRES_USER`, `POSTGRES_PASSWORD` y `POSTGRES_DB` son usadas por Docker Compose. El backend carga `.env` desde la raíz al ejecutarse dentro de `backend`.

## Comandos útiles

### Backend

```powershell
Set-Location .\backend

# Formatear
gofmt -w .

# Verificar código
go vet ./...

# Compilar
go build ./...

# Ejecutar pruebas unitarias
go test ./...

# Ejecutar pruebas de integración con Docker
go test -tags=integration ./...

Set-Location ..
```

Las pruebas de integración requieren Docker activo y pueden crear contenedores efímeros de PostgreSQL y Redis.

### Frontend

```powershell
Set-Location .\frontend

# Servidor de desarrollo
npm start

# Compilar
npm run build

# Ejecutar pruebas
npm test

Set-Location ..
```

## Estructura y mantenimiento

La descripción actualizada de carpetas y responsabilidades está en [docs/ESTRUCTURA_DEL_PROYECTO.md](./docs/ESTRUCTURA_DEL_PROYECTO.md).

Desde ahora, toda modificación estructural del repositorio debe actualizar este README y el documento de estructura:

- Añade nuevos archivos o carpetas relevantes al árbol.
- Conserva solo como omitidos los artefactos generados: `node_modules/`, carpetas `dist/`, resultados temporales y datos locales.
- Actualiza los requisitos si cambia una versión de Go, Node.js, Angular, Docker o PostgreSQL.
- Actualiza los pasos de instalación, migración o arranque si cambia `.env.example`, Docker Compose o los scripts de npm.
- Registra nuevos módulos o scripts de Go y nuevos módulos o rutas del frontend.

## API principal

- `GET /api/health`: estado del servicio.
- `POST /api/auth/login`: inicio de sesión.
- `POST /api/auth/refresh`: rotación del refresh token.
- `POST /api/auth/logout`: cierre de sesión.
- `GET /api/events`: listado público paginado.
- `GET /api/events/{id}`: detalle público.
- `POST /api/events` y `PUT /api/events/{id}`: gestión de eventos; requiere `admin`.
- `GET /api/admin/events`: eventos para administración; requiere `admin`.
- `POST /api/bookings`: crea una reserva; requiere autenticación.
- `GET /api/bookings/{id}`: consulta una reserva propia o una reserva como `admin`.
- `POST /api/bookings/{id}/confirm`: confirma una reserva propia.
- `DELETE /api/bookings/{id}`: cancela una reserva propia.
- `GET /api/admin/bookings`: listado administrativo; requiere `admin`.

## Funciones principales

### Backend

- `backend/main.go` conecta PostgreSQL y Redis, crea las dependencias y registra las rutas HTTP.
- `backend/internal/auth/` implementa usuarios, JWT, refresh tokens, middleware y limitación de login.
- `backend/internal/events/` implementa el dominio, casos de uso, repositorio y handlers de eventos.
- `backend/internal/bookings/` implementa reservas idempotentes, confirmación, cancelación y retenciones en Redis.
- `backend/internal/cleanup/` expira periódicamente las reservas pendientes vencidas.
- `backend/internal/ratelimit/` limita los intentos de autenticación con Redis.

### Frontend

- `frontend/src/app/core/auth/` contiene autenticación, interceptor y protección administrativa.
- `frontend/src/app/features/events/` contiene listado y detalle de eventos.
- `frontend/src/app/features/bookings/` contiene selección y checkout de reservas.
- `frontend/src/app/features/admin/` contiene las vistas administrativas de eventos y reservas.
- `frontend/src/app/app.routes.ts` define las rutas de la aplicación.
- `frontend/proxy.conf.json` redirige `/api` hacia el backend local.

## Solución rápida de problemas

- Si el backend indica que falta `DATABASE_URL` o `JWT_SECRET`, verifica que `.env` exista en la raíz.
- Si Docker no puede resolver el puerto PostgreSQL, termina procesos locales que estén usando `5433` o cambia el mapeo en `docker-compose.yml`.
- Si Angular no alcanza la API, confirma que el backend esté escuchando en `8080`.
- Si Redis falla al iniciar el backend, confirma `docker compose ps` y `REDIS_ADDR`.
- Si una reserva indica capacidad agotada, revisa `capacity` y `sold` del evento y espera a que expire una reserva pendiente.
