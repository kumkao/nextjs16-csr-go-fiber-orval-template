# WMS — Copilot Instructions

This is a full-stack WMS (Warehouse Management System) template with **end-to-end type safety** via the `swaggo → orval` pipeline.
- **Frontend**: Next.js 15 (App Router, CSR-only), TypeScript, Mantine 7, mantine-datatable, TanStack Query v5, Zustand, Axios, orval, React Hook Form + Zod
- **Backend**: Go 1.22+, Fiber v2, GORM v2 + PostgreSQL, Atlas versioned migrations, golang-jwt, `markbates/goth` (OAuth), `pquerna/otp` (TOTP), Viper, validator/v10, swaggo
- **Backend**: Go 1.22+, Fiber v2, GORM v2 + PostgreSQL, Atlas versioned migrations, golang-jwt, Viper, validator/v10, swaggo

---

## E2E Type Safety Pipeline

```
Go DTOs (dto/)  →  swag init  →  backend/docs/swagger.json
                                          │
                                   pnpm generate (orval)
                                          │
                         ┌────────────────┴────────────────────┐
               src/generated/model/           src/generated/*.hooks.ts
               (TS types — auto)              (TanStack Query hooks — auto)
                         │
               src/schemas/*.ts   (Zod, must satisfies generated types)
```

**Never hand-write** files inside `src/generated/`. Run `pnpm generate` after any backend DTO or route change.

---

## Deployment

### Runtime Model
- Every app has its own production `Dockerfile`
- Frontend: build static CSR output, then serve it from Nginx inside the container
- Backend: multi-stage Go build, then run the compiled binary in a slim runtime image
- Production deploys to Docker Engine using Docker Swarm mode via `docker compose`
- Traefik is the reverse proxy in front of both frontend and backend services
- OpenTelemetry is the standard tracing layer for both frontend and backend

### Routing Rules
- Traefik handles TLS termination and reverse proxying
- Route frontend traffic to the Nginx container that serves the built static output
- Route backend traffic to the Fiber container
- Keep host/path routing declarative in labels or Swarm stack config, not in app code

### Observability Rules
- Instrument backend requests with OpenTelemetry traces
- Propagate trace context through HTTP calls from frontend to backend
- Send spans to an OpenTelemetry Collector, not directly to vendor-specific tracing backends
- Keep trace/exporter configuration in environment variables

---

## Authentication

This project uses a **BetterAuth-equivalent composed auth stack** — no single auth framework, same features:

| Concern | Package |
|---|---|
| JWT access tokens (15 min) | `golang-jwt/jwt/v5` |
| Password hashing | `golang.org/x/crypto/bcrypt` (cost=12) |
| Social OAuth (Google, GitHub…) | `markbates/goth` + `shareed2k/goth_fiber` |
| TOTP / 2FA | `pquerna/otp` |
| Session persistence | `sessions` table in PostgreSQL (GORM) |

All login methods (password, OAuth, magic link) produce the same `sessions` table row.
Refresh tokens are **opaque** (32-byte random), stored as SHA-256 hash in DB, rotated on every use.
JWT access tokens carry `sub` (userID), `email`, `role`.

### Auth Routes
```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
DELETE /api/v1/auth/logout
GET    /api/v1/auth/oauth/:provider          → redirect to provider
GET    /api/v1/auth/oauth/:provider/callback → upsert user, create session
POST   /api/v1/auth/2fa/setup
POST   /api/v1/auth/2fa/verify
POST   /api/v1/auth/2fa/validate
```

### Auth Package Layout
```
internal/auth/
  handler.go    # thin Fiber handlers
  service.go    # issue/rotate tokens, verify TOTP
  repository.go # sessions table CRUD
  jwt.go        # sign/verify JWT
  password.go   # bcrypt helpers
  oauth.go      # goth provider registration
  totp.go       # pquerna/otp helpers
  dto.go        # LoginRequest, TokenResponse, TOTPSetupResponse…
```
## Authentication

**Current:** username + password only.
**Future (additive — no existing code changes):** OAuth social login, Azure AD (OIDC via `goth azureadv2`), on-prem LDAP AD (`go-ldap/ldap`).

| Concern | Package | When |
|---|---|---|
| JWT access tokens (15 min) | `golang-jwt/jwt/v5` | Now |
| Password hashing | `golang.org/x/crypto/bcrypt` (cost=12) | Now |
| Session persistence | `sessions` table in PostgreSQL (GORM) | Now |
| OAuth2 / Azure AD OIDC | `markbates/goth` + `shareed2k/goth_fiber` | Future |
| On-prem Active Directory | `go-ldap/ldap` | Future |

All login methods produce the same `sessions` row — `provider` column records the method used.
Refresh tokens are **opaque** (32-byte random), stored as SHA-256 hash, rotated on every use.
JWT access tokens carry `sub` (userID), `email`, `role`.

### AuthProvider Interface
Every login method implements `AuthProvider`. Adding a new provider = new file in `providers/`, zero changes elsewhere.
```go
type AuthProvider interface {
    Authenticate(ctx context.Context, credentials any) (*Identity, error)
    ProviderName() string
}
```

### Auth Routes
```
# Ships now
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
DELETE /api/v1/auth/logout

# Add when needed — no existing routes change
GET    /api/v1/auth/oauth/:provider
GET    /api/v1/auth/oauth/:provider/callback
```

### Auth Package Layout
```
internal/auth/
  provider.go        # AuthProvider interface + Identity + sentinel errors
  handler.go         # thin Fiber handlers
  service.go         # Login(), Refresh(), Logout() — provider-agnostic
  repository.go      # sessions + users GORM queries
  jwt.go             # sign/verify JWT
  dto.go             # LoginRequest, TokenResponse…
  providers/
    password.go      # ✅ ships now
    ldap.go          # 🔲 on-prem Active Directory
    oauth.go         # 🔲 OAuth2 / Azure AD OIDC
```

---

## Architecture Rules

### Frontend
- Every `.tsx` page file **must** begin with `'use client';` — this is a CSR-only app.
- API hooks come from `src/generated/*.hooks.ts` (orval output). Never write manual TanStack Query hooks for API calls.
- DTO types come from `src/generated/model/`. Never duplicate them in `src/types/`.
- `src/hooks/` is for **non-API** custom hooks only (`useDebounce`, `usePermission`, etc.).
- The only Axios setup needed is `src/lib/api/mutator.ts` — the orval custom mutator with JWT interceptors.
- Global state (auth token, user) lives in Zustand stores under `src/stores/`. Use `persist` middleware.
- Zod schemas live in `src/schemas/` and must use `satisfies z.ZodType<GeneratedRequestType>` to stay in sync with backend DTOs.

### Backend
- **Handler → Service → Repository** — strict layering, no skipping.
- Handlers: parse input, call service, return response. Zero business logic.
- Services: business logic only. Depend on repository **interface**, never the concrete struct.
- Repositories: GORM queries only. No business logic.
- All request validation via `go-playground/validator/v10` struct tags on DTOs.
- All responses via helpers in `pkg/response/` — never write raw `c.JSON(...)` in handlers.
- Never expose raw Go error messages to the client.
- **Every exported handler must have complete `swaggo` comments** with typed `@Success` DTOs — these drive frontend types.

---

## API Response Shape

Always use this envelope. Never return bare data.

```json
{ "success": true,  "message": "OK", "data": { ... } }
{ "success": true,  "message": "OK", "data": [...], "pagination": { "page":1, "limit":20, "total":100, "total_pages":5 } }
{ "success": false, "message": "Validation failed", "errors": [{ "field": "email", "message": "..." }] }
```

---

## Naming Conventions

### Frontend
- Components: `PascalCase.tsx` — `ProductTable.tsx`
- Custom hooks (non-API): `use` prefix — `useDebounce.ts`
- Generated hooks: orval-named, do not rename — `useGetProducts`
- Stores: `<domain>Store.ts` — `authStore.ts`
- Schemas: `<action><Domain>Schema` — `createProductSchema`
- Generated types: as-is from orval — `ProductResponse`, `CreateProductRequest`

### Backend
- Files: `snake_case` — `product_handler.go`
- Packages: lowercase singular — `handler`, `service`, `repository`
- Exported: `PascalCase`, unexported: `camelCase`
- DTOs: `<Action><Domain>Request` / `<Domain>Response`
- Models: `PascalCase` singular GORM model — table auto-pluralizes

---

## Key Patterns to Follow

### Mantine DataTable with Generated Hook
```tsx
// Import from generated output — NOT from a hand-written hook file
import { useGetProducts } from '@/generated/products.hooks';

const { data, isFetching } = useGetProducts({ page, limit, search, sort, order });

<DataTable
  withTableBorder
  highlightOnHover
  records={data?.data ?? []}
  totalRecords={data?.pagination?.total ?? 0}
  recordsPerPage={limit}
  page={page}
  onPageChange={setPage}
  recordsPerPageOptions={[10, 20, 50]}
  onRecordsPerPageChange={(s) => { setLimit(s); setPage(1); }}
  fetching={isFetching}
  sortStatus={sortStatus}
  onSortStatusChange={setSortStatus}
  columns={[...]}
/>
```

### orval Custom Mutator (replaces plain apiClient)
```typescript
// src/lib/api/mutator.ts
// Includes silent refresh logic: on 401, attempt one token refresh,
// queue concurrent requests, then replay. On refresh failure, logout.
export const customInstance = <T>(config: AxiosRequestConfig): Promise<T> =>
  axiosInstance(config).then((res) => res.data);
```

### Fiber Handler with Full Swaggo Annotation (Backend)
```go
// @Summary  List products
// @Tags     products
// @operationId getProducts
// @Produce  json
// @Param    page   query int    false "Page"  default(1)
// @Param    limit  query int    false "Limit" default(20)
// @Success  200 {object} response.PaginatedResponse[dto.ProductResponse]
// @Router   /products [get]
func (h *ProductHandler) GetProducts(c *fiber.Ctx) error {
    var q dto.PaginationQuery
    if err := c.QueryParser(&q); err != nil {
        return response.BadRequest(c, "invalid query", nil)
    }
    q.SetDefaults()
    items, total, err := h.svc.GetProducts(c.Context(), q)
    if err != nil {
        return response.InternalError(c, err)
    }
    return response.Paginated(c, items, total, q)
}
```

---

## Database Rules
- Database engine is PostgreSQL
- All table names are `UPPER_SNAKE_CASE`
- All schema names are `UPPER_SNAKE_CASE`
- All field / column names are `snake_case`
- Every table should include `created_at`, `last_updated`, and `deleted_at`
- Use `deleted_at` for soft delete and `last_updated` for the latest update timestamp

## Do / Don't

| Do | Don't |
|---|---|
| Import API hooks from `@/generated/*.hooks` | Hand-write TanStack Query hooks for API calls |
| Import DTO types from `@/generated/model` | Duplicate backend types in `src/types/` |
| Run `swag init` + `pnpm generate` after DTO/route changes | Let generated files fall out of sync |
| Use `satisfies z.ZodType<GeneratedType>` in Zod schemas | Let Zod schema silently diverge from backend DTO |
| Use `useDebouncedValue(search, 300)` for search inputs | Trigger queries on every keystroke |
| Use `notifications.show` for toasts | Use `alert()` or custom toast state |
| Use repository interface in service constructor | Import GORM directly in service layer |
| Use `c.Context()` when calling services in handlers | Ignore context propagation |
| Write complete `swaggo` comments on every handler | Use `interface{}` in `@Success` annotations |
| Use Atlas versioned SQL migrations under `internal/database/migrations/` | Call `db.AutoMigrate()` in production |
| Soft-delete with `gorm.Model` (DeletedAt) | Hard-delete user/order/product records |
| Store dates as UTC, serialize as ISO 8601 | Use local time or Unix timestamps in API |
| Use `uint` IDs consistently backend ↔ frontend | Mix UUID and uint ID strategies |
| Store refresh tokens as SHA-256 hash in DB | Store raw token or use stateless JWT for refresh |
| Use `goth` + `goth_fiber` for OAuth providers | Hand-roll OAuth redirect/callback flows |
| Rotate refresh token on every `/auth/refresh` call | Reuse the same refresh token indefinitely |
| Add new auth methods in `providers/` only | Modify service/session logic to add a provider |
| Use `goth azureadv2` for Azure AD (OIDC) | Hand-roll Azure AD OAuth flows |
| Use `go-ldap/ldap` simple bind for on-prem AD | Store AD passwords locally |
