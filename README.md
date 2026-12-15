# E-Commerce API

API REST de e-commerce construida con **Go 1.26**, **Fiber v3** y **GORM**, siguiendo los principios de **Clean Architecture**.

## Características

- Autenticación JWT (registro y login)
- CRUD de productos con paginación y filtros
- Gestión de órdenes de compra con control de stock
- Relación usuario-órdenes con autorización por roles
- Base de datos PostgreSQL con migraciones automáticas
- Documentación OpenAPI 2.0 generada con **go-swagger** y Swagger UI interactiva
- Interfaz gráfica reactiva con **Fiber HTML templates**, **Datastar**, **TailwindCSS** (panel) y CSS propio estilo **FreshCart** (tienda)
- Tienda pública estilo **FreshCart**: catálogo filtrable, carga incremental, carrito en `localStorage` y checkout autenticado
- Rate limiting con respuestas JSON `429`, upload multipart PNG/JPG y validación JWT RS256 vía JWKS (Auth0)
- Pruebas unitarias y de integración
- Docker y Docker Compose para despliegue rápido

## Estructura del Proyecto

```
ecommerce-api/
├── cmd/api/              # Punto de entrada de la aplicación
├── config/               # Configuración por variables de entorno
├── domain/               # Interfaces de repositorio (puertos)
├── entity/               # Entidades del dominio (modelos GORM)
├── usecase/              # Lógica de negocio (casos de uso)
├── repository/           # Implementaciones de persistencia (adaptadores)
├── delivery/http/        # Handlers, middleware, DTOs y rutas
│   ├── handler/          # Controladores HTTP
│   ├── middleware/       # Middleware de autentización JWT
│   └── dto/              # Objetos de transferencia de datos
├── pkg/                  # Paquetes transversales
│   ├── database/         # Conexión y migraciones PostgreSQL
│   └── jwt/              # Generación y validación de tokens
├── tests/                # Pruebas
│   ├── unit/             # Pruebas unitarias (con mocks)
│   └── integration/      # Pruebas de integración (SQLite en memoria)
├── docs/                 # Anotaciones go-swagger y spec OpenAPI generado
├── web/                  # Plantillas HTML embebidas de la interfaz gráfica
│   ├── embed.go          # embed.FS de las vistas
│   └── views/            # Layouts, páginas y parciales
│       ├── layouts/      # base.html (panel) y store.html (tienda)
│       ├── shop/         # portada, carrito, login, registro y pedidos
│       └── partials/     # grids, tarjetas y controles de carga incremental
├── Dockerfile
├── docker-compose.yml
└── .env.example
```

## Requisitos

- Go 1.26+
- Docker y Docker Compose (opcional, para despliegue con contenedores)

## Inicio Rápido

### Con Docker Compose (recomendado)

```bash
docker-compose up --build
```

La API estará disponible en `http://localhost:3000` y la documentación Swagger en `http://localhost:3000/docs`.

### Sin Docker

1. Copiar el archivo de variables de entorno:
   ```bash
   cp .env.example .env
   ```

2. Ajustar las variables de entorno según tu configuración de PostgreSQL.

3. Instalar dependencias y ejecutar:
   ```bash
   go mod download
   go run cmd/api/main.go
   ```

## Endpoints

### Autenticación

Las rutas `/auth/*` son las de la autenticación híbrida y `/api/v1/auth/*`
se mantienen como alias compatibles.

| Método | Ruta                       | Descripción                          | Auth |
|--------|----------------------------|--------------------------------------|------|
| POST   | `/auth/register`           | Registrar usuario (bcrypt coste 12)  | No   |
| POST   | `/auth/login`              | Iniciar sesión                       | No   |
| GET    | `/auth/google/login`       | Inicia el flujo OAuth con Google     | No   |
| GET    | `/auth/google/callback`    | Callback OAuth y creación de sesión  | No   |
| POST   | `/api/v1/auth/register`    | Alias del registro                   | No   |
| POST   | `/api/v1/auth/login`       | Alias del login                      | No   |

El registro crea usuarios con rol `customer`. El login local bloquea la cuenta
durante 5 minutos tras 3 fallos consecutivos; mientras esté bloqueada responde
`429 Too Many Requests` con `retry_after` y la cabecera `Retry-After`, sin
evaluar la contraseña. Un login correcto reinicia el contador.

Google OAuth usa `state` aleatorio en una cookie temporal `HttpOnly` para
proteger el callback (CSRF). Los emails incluidos en `ADMIN_EMAILS` reciben rol
`admin`; el resto se registra como `customer`. En ambos casos se emite el mismo
JWT (`user_id`, `email`, `role`) y se guarda en la cookie `access_token`.

### Productos

| Método | Ruta                  | Descripción                    | Auth  |
|--------|-----------------------|--------------------------------|-------|
| GET    | `/api/v1/products`    | Listar productos (paginado)    | No    |
| GET    | `/api/v1/products/:id`| Obtener producto por ID        | No    |
| POST   | `/api/v1/products`    | Crear producto                 | Admin |
| PUT    | `/api/v1/products/:id`| Actualizar producto            | Admin |
| DELETE | `/api/v1/products/:id`| Eliminar producto              | Admin |

Los productos guardan su categoría en una tabla independiente (`categories`) y
exponen `category_id`, `category` (nombre) y `category_slug`. Al crear o
actualizar se acepta `category_id` de una categoría existente o `category` con
el nombre para crearla si no existe.

### Categorías

| Método | Ruta                        | Descripción                   | Auth  |
|--------|-----------------------------|-------------------------------|-------|
| GET    | `/api/v1/categories`        | Listar categorías             | No    |
| POST   | `/api/v1/categories`        | Crear categoría por nombre    | Admin |

### Órdenes

| Método | Ruta                        | Descripción                        | Auth |
|--------|-----------------------------|------------------------------------|------|
| POST   | `/api/v1/orders`            | Crear orden                        | Sí   |
| GET    | `/api/v1/orders`            | Listar órdenes del usuario         | Sí   |
| GET    | `/api/v1/orders/:id`        | Obtener orden por ID               | Sí   |
| PATCH  | `/api/v1/orders/:id/status` | Actualizar estado de orden         | Admin|

### Documentación

La documentación OpenAPI se genera con la CLI de [go-swagger](https://github.com/go-swagger/go-swagger)
a partir de anotaciones en el código (`cmd/api/main.go`, `docs/docs.go` y los handlers).

| Método | Ruta            | Descripción                          |
|--------|-----------------|--------------------------------------|
| GET    | `/docs`         | Swagger UI interactiva               |
| GET    | `/swagger.json` | Spec OpenAPI 2.0 (JSON)              |
| GET    | `/swagger`      | Redirige a `/docs`                   |
| GET    | `/health`       | Health check                         |

### Interfaz Gráfica

La aplicación incluye una tienda pública y un panel reactivo construidos con
**Fiber HTML templates** (motor `gofiber/template/html/v3`) y **Datastar** (SSE).
El panel usa TailwindCSS; la tienda adopta el CSS propio del template
[FreshCart](https://github.com/codescandy/freshcart-tailwind-ecommerce-HTML-template).
Las plantillas se embeben en el binario mediante `embed.FS`.

#### Tienda pública (`/shop`)

La portada replica el diseño de FreshCart: top bar, header sticky con buscador,
hero, promociones, grid de categorías, grid de productos, features y footer.
Conserva el filtro por nombre/categoría con Datastar y el botón **"Cargar más productos"**.

| Método | Ruta                    | Descripción                                      | Auth  |
|--------|-------------------------|--------------------------------------------------|-------|
| GET    | `/`                     | Redirige a la tienda (`/shop`)                   | No    |
| GET    | `/shop`                 | Portada con catálogo y categorías                | No    |
| GET    | `/shop/category/:slug`  | Catálogo filtrado por categoría                  | No    |
| GET    | `/shop/category/:slug/products` | Filtra el catálogo de la categoría (SSE) | No   |
| GET    | `/shop/category/:slug/products/more` | Siguiente página de la categoría (SSE) | No |
| GET    | `/shop/products`        | Filtra el catálogo y reinicia la paginación (SSE) | No    |
| GET    | `/shop/products/more`   | Siguiente página del catálogo (SSE)              | No    |
| GET    | `/shop/cart`            | Vista del carrito                                | No    |
| POST   | `/shop/cart/items`      | Valida stock al agregar un ítem (JSON)           | No    |
| PATCH  | `/shop/cart/items/:id`  | Valida stock al cambiar la cantidad (JSON)       | No    |
| GET    | `/shop/login`           | Formulario de ingreso                            | No    |
| POST   | `/shop/login`           | Inicia sesión con cookie `access_token`          | No    |
| GET    | `/shop/register`        | Formulario de registro                           | No    |
| POST   | `/shop/register`        | Registra al cliente, inicia sesión y redirige    | No    |
| POST   | `/shop/checkout`        | Crea la orden desde el carrito (JSON)            | Sí    |
| GET    | `/shop/orders`          | Historial de pedidos del cliente                 | Sí    |
| GET    | `/shop/logout`          | Cierra la sesión                                 | No    |

El carrito se guarda en `localStorage` del navegador. El JavaScript embebido
en `web/views/layouts/store.html` mantiene el contador, las cantidades, el
subtotal y el drawer lateral. Cada operación de agregar o cambiar cantidad
consulta el backend (`/shop/cart/items`) para validar el stock real antes de
actualizar la interfaz; si el backend responde `409`, se muestra el mensaje y el
máximo disponible. Al finalizar la compra envía
`{"items":[{"product_id":1,"quantity":2}]}` a `/shop/checkout`; si la sesión no
existe, redirige a `/shop/login?next=/shop/cart`. El checkout reutiliza
`OrderUseCase.Create`, consolida líneas repetidas, valida stock y lo descuenta
con un `UPDATE` condicional dentro de una transacción para evitar sobreventa.

#### Panel de control (`/ui`)

| Método | Ruta                  | Descripción                                   | Auth  |
|--------|-----------------------|-----------------------------------------------|-------|
| GET    | `/ui/login`           | Formulario de acceso                          | No    |
| POST   | `/ui/login`           | Inicia sesión y guarda la cookie `access_token` | No  |
| GET    | `/ui/logout`          | Cierra la sesión                              | No    |
| GET    | `/ui`                 | Panel de productos, usuarios y órdenes        | Sí    |
| GET    | `/ui/products`        | Parcial del catálogo (filtros y reset de página) | Sí  |
| GET    | `/ui/products/more`   | Siguiente página para "Cargar más"            | Sí    |
| POST   | `/ui/products`        | Crea un producto                              | Admin |
| DELETE | `/ui/products/:id`    | Elimina un producto                           | Admin |
| GET    | `/ui/users`           | Parcial de usuarios (filtro por nombre)       | Admin |
| GET    | `/ui/users/more`      | Siguiente página de usuarios                  | Admin |
| GET    | `/ui/orders`          | Parcial de órdenes (filtro por estado)        | Admin |
| GET    | `/ui/orders/more`     | Siguiente página de órdenes                   | Admin |
| POST   | `/ui/orders/status`   | Cambia el estado de una orden (JSON)          | Admin |
| POST   | `/ui/upload`          | Sube una imagen PNG/JPG (multipart)           | Admin |

El panel permite filtrar el catálogo por **nombre** y **categoría** de forma
combinada, y la paginación usa carga incremental mediante el botón
**"Cargar más productos"** (los resultados se agregan al grid sin recargar la página).

Para administradores, el panel incluye además dos secciones con la misma
paginación incremental:

- **Usuarios registrados**: lista cada usuario con su rol y la cantidad de
  órdenes asociadas, con filtro por nombre.
- **Órdenes**: historial de compras con cliente, total, ítems, fecha y estado,
  con filtro por `status` (`pending`, `paid`, `shipped`, `delivered`, `cancelled`).
  Cada fila tiene un botón **"Gestionar"** que abre un modal con el detalle de
  los productos, cantidades y precios unitarios, y permite cambiar el estado.
  El cambio se envía a `POST /ui/orders/status` y actualiza el badge sin recargar.

Cada sección mantiene sus propias señales de Datastar (`userSearchName`/`userPage`
y `orderStatus`/`orderPage`), por lo que filtrar o cargar más en una no afecta a
las demás.

El acceso al panel usa la cookie HttpOnly `access_token` emitida por `POST /ui/login`
(compartida con la tienda, que la emite en `/shop/login` y `/shop/register`).
Los usuarios con rol `customer` pueden explorar el catálogo en modo lectura; las
mutaciones requieren rol `admin`. El registro público crea usuarios `customer`,
por lo que para administrar el panel hay que promover una cuenta en la base de datos:

```sql
UPDATE users SET role = 'admin' WHERE email = 'admin@example.com';
```

Luego inicia sesión de nuevo en `http://localhost:3000/ui/login` para refrescar el JWT.

#### Seguridad y límites

- **Rate limiting**: límite global y por ruta; al excederse se responde JSON con
  status `429` y un mensaje explicativo.
- **Bloqueo de cuenta**: 3 credenciales incorrectas consecutivas bloquean la
  cuenta 5 minutos (`locked_until`). Mientras está bloqueada se responde `429`
  con `retry_after` y `Retry-After`; el login correcto reinicia el contador.
- **Contraseñas**: bcrypt con coste 12.
- **Google OAuth**: `state` aleatorio en cookie `HttpOnly` de 5 minutos,
  scopes `openid`, `userinfo.email` y `userinfo.profile`, y validación de email
  verificado. Los administradores se definen con `ADMIN_EMAILS`.
- **Imágenes**: `ImageURL` en el producto y subida multipart PNG/JPG en
  `/ui/upload` y `/api/v1/products/upload-image` (solo administradores).
- **JWT**: tokens HS256 emitidos por el propio servicio y validación opcional
  RS256 con JWKS de Auth0 en las rutas API.

#### Regenerar el spec

Instalar la CLI (una sola vez):

```bash
go install github.com/go-swagger/go-swagger/cmd/swagger@latest
```

Generar y validar el spec:

```bash
swagger generate spec -w ./cmd/api -o ./docs/swagger.json
swagger generate spec -w ./cmd/api -o ./docs/swagger.yaml --format yaml
swagger validate ./docs/swagger.json
```

El archivo `docs/swagger.json` se embebe en el binario (`docs/embed.go`) y se sirve
desde `/swagger.json`; la UI (`go-openapi/runtime/server-middleware/docui`) se expone
en `/docs` montada sobre Fiber v3 mediante el adaptor `net/http`.

## Ejemplos de Uso

### Registrar usuario

```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Juan Pérez","email":"juan@example.com","password":"secret123"}'
```

### Iniciar sesión

```bash
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"juan@example.com","password":"secret123"}'
```

Los mismos endpoints están disponibles en `/auth/register` y `/auth/login`.

### Iniciar sesión con Google

Configura `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` y registra como redirect URI
`http://localhost:3000/auth/google/callback`. Después abre en el navegador:

```text
http://localhost:3000/auth/google/login
```

### Crear producto (requiere token de admin)

```bash
curl -X POST http://localhost:3000/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"Laptop Gamer","description":"RTX 4070","price":1299.99,"stock":10,"category":"electronics"}'
```

### Crear orden

```bash
curl -X POST http://localhost:3000/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"items":[{"product_id":1,"quantity":2}]}'
```

## Pruebas

```bash
# Pruebas unitarias
go test ./tests/unit/... -v

# Pruebas de integración
go test ./tests/integration/... -v

# Todas las pruebas con cobertura
go test ./... -cover
```

## Variables de Entorno

| Variable                | Default       | Descripción                    |
|-------------------------|---------------|--------------------------------|
| `APP_PORT`              | `3000`        | Puerto del servidor            |
| `APP_ENV`               | `development` | Entorno de ejecución           |
| `DB_HOST`               | `localhost`   | Host de PostgreSQL             |
| `DB_PORT`               | `5432`        | Puerto de PostgreSQL           |
| `DB_USER`               | `postgres`    | Usuario de PostgreSQL          |
| `DB_PASSWORD`           | `postgres`    | Contraseña de PostgreSQL       |
| `DB_NAME`               | `ecommerce`   | Nombre de la base de datos     |
| `DB_SSLMODE`            | `disable`     | Modo SSL de PostgreSQL         |
| `JWT_SECRET`            | -             | Clave secreta para firmar JWT  |
| `JWT_EXPIRATION_HOURS`  | `24`          | Duración del token en horas    |

## Arquitectura

El proyecto sigue **Clean Architecture** con las siguientes capas:

1. **Entity**: Modelos de datos (estructuras GORM)
2. **Domain**: Interfaces de repositorio (contratos que el dominio define)
3. **Usecase**: Lógica de negocio (independiente de frameworks)
4. **Repository**: Implementación de persistencia (adaptadores de GORM)
5. **Delivery/HTTP**: Handlers, middleware y DTOs (capa de presentación)

Las dependencias fluyen hacia adentro: `Delivery → Usecase → Domain ← Repository`.
