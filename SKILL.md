---
name: wms-fullstack
description: >
  Full-stack WMS template skill. Covers Next.js 15 (CSR) + Mantine + Go Fiber conventions,
  folder structure, API contract, naming rules, and orval-based e2e type-safe code generation.
  USE FOR: generating handlers, DTOs, orval config, datatable pages, stores. Swaggo → orval pipeline.
applyTo: "**"
---

# WMS — Full-Stack Template Reference

## Stack Overview

### Frontend
| Concern | Library | Version |
|---|---|---|
| Framework | Next.js (App Router, all pages `'use client'`) | 15.x |
| Language | TypeScript | 5.x strict |
| UI | `@mantine/core`, `@mantine/hooks`, `@mantine/notifications` | 7.x |
| Table | `mantine-datatable` | 9.x |
| Server state | `@tanstack/react-query` | 5.x |
| Client state | `zustand` | 5.x |
| HTTP client | `axios` | 1.x |
| **API codegen** | **`orval`** | **7.x — generates typed hooks from OpenAPI** |
| Forms | `react-hook-form` + `zod` | RHF 7.x / Zod 3.x |
| Dates | `dayjs` | Mantine peer dep |
| Lint/Format | `eslint` + `prettier` + `husky` + `lint-staged` | |

### Backend
| Concern | Library | Version |
|---|---|---|
| Framework | `gofiber/fiber/v2` | v2.x |
| Language | Go | 1.22+ |
| ORM | `gorm.io/gorm` + `gorm.io/driver/postgres` | v1.x |
| Migrations | `atlas` | Versioned SQL migrations |
| **Auth (JWT)** | **`golang-jwt/jwt/v5`** | **Short-lived access tokens (15 min)** |
| **Auth (OAuth/OIDC — future)** | **`markbates/goth` + `shareed2k/goth_fiber`** | **OAuth2 + Azure AD OIDC when needed** |
| **Auth (on-prem AD — future)** | **`go-ldap/ldap`** | **LDAP bind against on-prem Active Directory** |
| Password | `golang.org/x/crypto/bcrypt` | cost=12 |
| Config | `spf13/viper` | env → struct binding |
| Validation | `go-playground/validator/v10` | DTO struct tags |
| Docs | `swaggo/swag` | OpenAPI 2.0 spec — source of truth for codegen |
| Dev reload | `air` | `.air.toml` |

### Infrastructure
- PostgreSQL 15+ via Docker Compose / Docker Swarm
- `frontend/Dockerfile` and `backend/Dockerfile` for production builds
- Frontend runtime uses Nginx to serve the built static output
- Traefik is the reverse proxy in production and routes to frontend/backend services
- OpenTelemetry is used for distributed tracing across frontend/backend services
- `.env` (gitignored) / `.env.example` (committed)
- `docker-compose.yml` at root as the Swarm stack file

### Deployment Model
- Local development can use plain Docker Compose
- Production deploys the same services to Docker Engine in Swarm mode using `docker compose` / stack deploy
- Frontend is built as a CSR static app, then served from Nginx in the container
- Backend is built in a multi-stage Dockerfile and runs as a separate container
- Traefik terminates HTTP traffic and forwards requests to the frontend or backend service based on host/path rules
- OpenTelemetry collector receives traces from the apps and forwards them to the chosen backend (for example Jaeger or Tempo)

---

## Project Structure

```
/
├── frontend/
│   ├── src/
│   │   ├── app/                  # Next.js App Router — all pages are 'use client'
│   │   │   ├── (auth)/           # Route group: login, register
│   │   │   ├── (dashboard)/      # Route group: protected pages
│   │   │   └── layout.tsx        # Root layout with Providers
│   │   ├── components/
│   │   │   ├── ui/               # Generic: AppShell, PageHeader, ConfirmModal
│   │   │   └── features/         # Feature-scoped: ProductTable, OrderForm
│   │   ├── generated/            # !! DO NOT EDIT — orval output (gitignored or committed)
│   │   │   ├── model/            #   TypeScript types generated from swagger.json DTOs
│   │   │   ├── products.ts       #   Axios caller functions per tag
│   │   │   └── products.hooks.ts #   TanStack Query hooks per tag
│   │   ├── hooks/                # Hand-written custom hooks ONLY (useDebounce, usePermission)
│   │   ├── lib/
│   │   │   ├── api/
│   │   │   │   └── mutator.ts    # Axios instance + interceptors (orval custom mutator)
│   │   │   └── utils/            # Pure utility functions
│   │   ├── stores/               # Zustand stores
│   │   └── schemas/              # Zod schemas for forms (shared with RHF via zodResolver)
│   ├── public/
│   ├── orval.config.ts           # orval codegen config — points to backend/docs/swagger.json
│   ├── next.config.ts
│   ├── tsconfig.json
│   └── package.json
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go           # Entrypoint: load config, init DB, start Fiber
│   ├── internal/
│   │   ├── config/               # Viper config struct + loader
│   │   ├── dto/                  # Request/Response DTOs with validator tags
│   │   ├── handler/              # Fiber route handlers (thin — delegate to service)
│   │   ├── middleware/           # Auth JWT, logger, CORS, error handler
│   │   ├── model/                # GORM models (snake_case table names)
│   │   ├── repository/           # DB queries via GORM (interface + impl)
│   │   └── service/              # Business logic (interface + impl)
│   ├── pkg/
│   │   ├── response/             # Standard JSON response helpers
│   │   └── validator/            # Custom validator rules
│   ├── internal/database/migrations/ # SQL migration files (up/down)
│   ├── docs/                     # swaggo generated docs
│   ├── .air.toml
│   ├── go.mod
│   └── go.sum
│
├── docker-compose.yml
├── .env.example
└── README.md
```

> **Generated code contract**: `src/generated/` is produced by running `pnpm generate` in the
> frontend. Never hand-write files inside `src/generated/`. Never hand-write TypeScript types
> that mirror backend DTOs — they come from the generator.

---

## API Contract

### Standard Response Envelope

All endpoints return this shape. Never return bare data without the envelope.

```json
// Success (list)
{
  "success": true,
  "message": "OK",
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 150,
    "total_pages": 8
  }
}

// Success (single)
{
  "success": true,
  "message": "OK",
  "data": { ... }
}

// Error
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    { "field": "email", "message": "must be a valid email address" }
  ]
}
```

### Pagination Query Parameters
```
GET /api/v1/products?page=1&limit=20&sort=created_at&order=desc&search=keyword
```

### HTTP Status Codes
| Scenario | Code |
|---|---|
| Success (read) | 200 |
| Created | 201 |
| No content (delete) | 204 |
| Bad request / validation | 400 |
| Unauthorized | 401 |
| Forbidden | 403 |
| Not found | 404 |
| Internal error | 500 |

---

## Naming Conventions

### Frontend
| Artifact | Convention | Example |
|---|---|---|
| Component file | PascalCase | `ProductTable.tsx` |
| Custom hook file | camelCase + `use` prefix | `useDebounce.ts` |
| Generated hook | orval-named (do not rename) | `useGetProducts` |
| Zustand store | camelCase + `Store` | `authStore.ts` |
| Zod schema | camelCase + `Schema` | `createProductSchema` |
| Route group folders | `(groupName)` | `(dashboard)/` |
| API route segment | kebab-case | `product-categories/` |
| `src/generated/` types | as generated — PascalCase | `ProductResponse` |

### Backend
| Artifact | Convention | Example |
|---|---|---|
| File name | snake_case | `product_handler.go` |
| Package name | lowercase singular | `handler`, `service` |
| Exported symbol | PascalCase | `GetProducts` |
| Unexported symbol | camelCase | `buildQuery` |
| DTO struct | PascalCase + `Request`/`Response` | `CreateProductRequest` |
| GORM model | PascalCase singular | `Product` |
| DB table | UPPER_SNAKE_CASE | `PRODUCTS` |
| Schema name | UPPER_SNAKE_CASE | `WAREHOUSE_CORE` |
| DB field name | snake_case | `created_at` |
| Router prefix | `/api/v1/` | `/api/v1/products` |

### Database Conventions
- Database engine: PostgreSQL
- All table names are `UPPER_SNAKE_CASE`
- All schema names are `UPPER_SNAKE_CASE`
- All field / column names are `snake_case`
- Default audit fields in every table: `created_at`, `last_updated`, `deleted_at`
- Treat `deleted_at` as the soft-delete marker; `last_updated` tracks the latest row mutation

---

## Code Patterns

### Backend: Standard Repository Interface
```go
// internal/repository/product_repository.go
type ProductRepository interface {
    FindAll(ctx context.Context, q dto.PaginationQuery) ([]model.Product, int64, error)
    FindByID(ctx context.Context, id uint) (*model.Product, error)
    Create(ctx context.Context, m *model.Product) error
    Update(ctx context.Context, m *model.Product) error
    Delete(ctx context.Context, id uint) error
}
```

### Backend: Standard Handler
```go
// internal/handler/product_handler.go
// @Summary  List products
// @Tags     products
// @Produce  json
// @Param    page   query int false "Page number" default(1)
// @Param    limit  query int false "Items per page" default(20)
// @Success  200 {object} response.PaginatedResponse[dto.ProductResponse]
// @Router   /products [get]
func (h *ProductHandler) GetProducts(c *fiber.Ctx) error {
    var q dto.PaginationQuery
    if err := c.QueryParser(&q); err != nil {
        return response.BadRequest(c, "invalid query parameters", nil)
    }
    q.SetDefaults()

    items, total, err := h.svc.GetProducts(c.Context(), q)
    if err != nil {
        return response.InternalError(c, err)
    }
    return response.Paginated(c, items, total, q)
}
```

### Backend: Standard pkg/response Helpers
```go
// pkg/response/response.go
func Success(c *fiber.Ctx, data any) error {
    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "success": true, "message": "OK", "data": data,
    })
}

func Paginated[T any](c *fiber.Ctx, data []T, total int64, q dto.PaginationQuery) error {
    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "success": true, "message": "OK", "data": data,
        "pagination": fiber.Map{
            "page": q.Page, "limit": q.Limit,
            "total": total, "total_pages": (total + int64(q.Limit) - 1) / int64(q.Limit),
        },
    })
}

func BadRequest(c *fiber.Ctx, msg string, errs any) error {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "success": false, "message": msg, "errors": errs,
    })
}

func InternalError(c *fiber.Ctx, err error) error {
    // log err internally, never expose raw error to client
    return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
        "success": false, "message": "internal server error",
    })
}
```

### Frontend: Orval Mutator (replaces plain `client.ts`)

Orval needs a **custom mutator** — a function it calls instead of raw fetch/axios.
This is where JWT injection and 401 handling live.

```typescript
// src/lib/api/mutator.ts
import axios, { type AxiosRequestConfig, type AxiosResponse } from 'axios';
import { useAuthStore } from '@/stores/authStore';

export const axiosInstance = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL,
  timeout: 10_000,
});

axiosInstance.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken;
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

axiosInstance.interceptors.response.use(
  (res) => res,
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().logout();
    }
    return Promise.reject(error);
  }
);

/**
 * This is the function orval calls for every generated request.
 * It unwraps the response envelope so callers get `data` directly.
 */
export const customInstance = <T>(
  config: AxiosRequestConfig,
): Promise<T> => {
  return axiosInstance(config).then((res: AxiosResponse<T>) => res.data);
};

// Required by orval for request cancellation support
export type ErrorType<E> = E;
```

### Frontend: orval Config

```typescript
// orval.config.ts  (frontend root)
import { defineConfig } from 'orval';

export default defineConfig({
  wms: {
    input: {
      target: '../backend/docs/swagger.json', // swaggo output
    },
    output: {
      mode: 'tags-split',          // one file per swagger @Tags group
      target: 'src/generated',
      schemas: 'src/generated/model',
      client: 'react-query',       // generates TanStack Query v5 hooks
      httpClient: 'axios',
      override: {
        mutator: {
          path: 'src/lib/api/mutator.ts',
          name: 'customInstance',
        },
        query: {
          useQuery: true,
          useMutation: true,
          signal: true,            // AbortSignal support
        },
      },
    },
  },
});
```

### Frontend: package.json scripts

```json
{
  "scripts": {
    "generate": "orval",
    "generate:watch": "orval --watch"
  }
}
```

> Run `pnpm generate` after every backend change that touches DTOs or routes.
> CI should run `pnpm generate` then fail if generated files differ from committed ones.

### Frontend: Using Generated Hooks in a Page

orval generates hooks named after the swagger `operationId`.
Name your Go handler swagger comments accordingly:

```go
// @Summary  List products
// @Tags     products
// @operationId getProducts
```

This generates `useGetProductsQuery` and `useGetProductsSuspenseQuery`.

```typescript
// generated (DO NOT EDIT): src/generated/products.hooks.ts
export const useGetProducts = (
  params?: GetProductsParams,
  options?: UseQueryOptions<PaginatedResponseProductResponse>,
) => useQuery({ queryKey: getGetProductsQueryKey(params), queryFn: ..., ...options });

export const useCreateProduct = (
  options?: UseMutationOptions<ApiResponseProductResponse, unknown, CreateProductRequest>,
) => useMutation({ mutationFn: (body) => createProduct(body), ...options });
```

Consume directly in components — no hand-written service or hook file needed:

```tsx
// src/app/(dashboard)/products/page.tsx (usage)
import { useGetProducts, useCreateProduct } from '@/generated/products.hooks';
import type { GetProductsParams } from '@/generated/model';

// ...
const { data, isFetching } = useGetProducts({ page, limit, search, sort, order });
const { mutate: createProduct } = useCreateProduct({
  onSuccess: () => queryClient.invalidateQueries({ queryKey: getGetProductsQueryKey() }),
});
```

### Frontend: Mantine DataTable Page (with generated hook)
```tsx
// src/app/(dashboard)/products/page.tsx
'use client';

import { useState } from 'react';
import { DataTable } from 'mantine-datatable';
import { Button, Group, TextInput } from '@mantine/core';
import { useDebouncedValue } from '@mantine/hooks';
import { useGetProducts } from '@/generated/products.hooks';

const PAGE_SIZES = [10, 20, 50];

export default function ProductsPage() {
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(20);
  const [search, setSearch] = useState('');
  const [sortStatus, setSortStatus] = useState<{ columnAccessor: string; direction: 'asc' | 'desc' }>({
    columnAccessor: 'createdAt',
    direction: 'desc',
  });
  const [debouncedSearch] = useDebouncedValue(search, 300);

  const { data, isFetching } = useGetProducts({
    page,
    limit,
    search: debouncedSearch,
    sort: sortStatus.columnAccessor,
    order: sortStatus.direction,
  });

  return (
    <>
      <Group justify="space-between" mb="md">
        <TextInput placeholder="Search..." value={search} onChange={(e) => setSearch(e.target.value)} />
        <Button>Add Product</Button>
      </Group>

      <DataTable
        withTableBorder
        highlightOnHover
        records={data?.data ?? []}
        totalRecords={data?.pagination?.total ?? 0}
        recordsPerPage={limit}
        page={page}
        onPageChange={setPage}
        recordsPerPageOptions={PAGE_SIZES}
        onRecordsPerPageChange={(size) => { setLimit(size); setPage(1); }}
        fetching={isFetching}
        sortStatus={sortStatus}
        onSortStatusChange={setSortStatus}
        columns={[
          { accessor: 'id', title: 'ID', sortable: true, width: 80 },
          { accessor: 'name', title: 'Name', sortable: true },
          { accessor: 'sku', title: 'SKU' },
          { accessor: 'createdAt', title: 'Created', sortable: true,
            render: ({ createdAt }) => new Date(createdAt).toLocaleDateString() },
        ]}
      />
    </>
  );
}
```

### Frontend: Zustand Auth Store
See **Authentication Architecture → Frontend: Zustand Auth Store** above for the full store
(includes `refreshToken` field and `setTokens` action required for silent refresh).

### Frontend: Zod Schema + React Hook Form
```typescript
// src/schemas/productSchema.ts
import { z } from 'zod';

export const createProductSchema = z.object({
  name: z.string().min(1, 'Name is required').max(100),
  sku: z.string().min(1, 'SKU is required').regex(/^[A-Z0-9-]+$/, 'SKU must be uppercase alphanumeric'),
  price: z.number({ coerce: true }).positive('Price must be positive'),
  stock: z.number({ coerce: true }).int().nonneg(),
});

export type CreateProductInput = z.infer<typeof createProductSchema>;
```

---

## Shared TypeScript Types

> **Do not hand-write DTO types.** They are generated into `src/generated/model/` by orval.
> Only define types here for things that are frontend-only (UI state, form values, etc.).

```typescript
// src/generated/model/ — generated from swagger.json, DO NOT EDIT
// e.g.: ProductResponse, CreateProductRequest, PaginatedResponseProductResponse

// src/schemas/productSchema.ts — form schema (Zod), NOT duplicating backend DTOs
import { z } from 'zod';
import type { CreateProductRequest } from '@/generated/model';

export const createProductSchema = z.object({
  name: z.string().min(1, 'Name is required').max(100),
  sku: z.string().min(1).regex(/^[A-Z0-9-]+$/, 'SKU must be uppercase alphanumeric'),
  price: z.number({ coerce: true }).positive(),
  stock: z.number({ coerce: true }).int().nonneg(),
}) satisfies z.ZodType<CreateProductRequest>; // compile-time check vs generated type

export type CreateProductInput = z.infer<typeof createProductSchema>;
```

The `satisfies z.ZodType<CreateProductRequest>` guard ensures the Zod schema stays
in sync with the generated backend DTO — TypeScript will error at build time if they diverge.

---

## Authentication Architecture

This project uses a **BetterAuth-equivalent composed stack** — no single monolithic auth library,
but the same features assembled from focused Go packages.

### Package Responsibilities

| Package | Role |
|---|---|
| `golang-jwt/jwt/v5` | Sign and verify short-lived JWT access tokens (15 min) |
| `golang.org/x/crypto/bcrypt` | Hash passwords at cost=12 |
| `markbates/goth` | Normalize 70+ OAuth providers into one interface |
| `shareed2k/goth_fiber` | Fiber adapter for goth |
| `pquerna/otp` | TOTP secret generation and code verification (2FA) |
| GORM `sessions` table | DB-backed refresh tokens — revokable, rotatable |

### Session / Token Model

Every login method (password, OAuth, magic link) produces the **same session record**:

```sql
CREATE TABLE sessions (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,   -- SHA-256 of the opaque refresh token
    provider     TEXT NOT NULL DEFAULT 'email', -- 'email' | 'google' | 'github' ...
    device_info  TEXT,
    ip_address   TEXT,
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at   TIMESTAMPTZ
);
CREATE INDEX ON sessions(user_id);
CREATE INDEX ON sessions(token_hash);
```

### Auth Flow: Email + Password

```
POST /api/v1/auth/login
  → validate DTO
  → bcrypt.CompareHashAndPassword
  → if 2FA enabled: return { requires_totp: true, totp_token: <short-lived JWT> }
  → generate opaque refresh token (crypto/rand, 32 bytes, base64url)
  → store SHA-256(refresh_token) in sessions table
  → sign JWT access token (sub=userID, exp=15min)
  → return { access_token, refresh_token, expires_in: 900 }
```

### Auth Flow: OAuth (Social Login)

```
GET /api/v1/auth/oauth/:provider          → goth_fiber: redirect to provider
GET /api/v1/auth/oauth/:provider/callback → goth_fiber: exchange code
  → upsert user (find by provider+provider_id OR email)
  → create session record (provider = 'google' / 'github' / ...)
  → sign JWT access token
  → redirect to frontend with tokens in query param or set-cookie
```

### Auth Flow: Refresh Token Rotation

```
POST /api/v1/auth/refresh  { refresh_token: "..." }
  → hash incoming token, look up in sessions
  → check not expired, not revoked
  → revoke old session record
  → create new session record (new refresh token)
  → sign new JWT access token
  → return { access_token, refresh_token, expires_in }
```

### Auth Flow: TOTP 2FA

```
POST /api/v1/auth/2fa/setup
  → generate TOTP secret (pquerna/otp)
  → return { secret, qr_code_url }  — user scans with authenticator app

POST /api/v1/auth/2fa/verify  { code: "123456" }
  → validate code against stored secret
  → mark user.totp_enabled = true

During login (if totp_enabled):
  → first response: { requires_totp: true, totp_token: <JWT, exp=5min> }
  → POST /api/v1/auth/2fa/validate { code, totp_token }
  → issue full session on success
```

### Backend: Auth Package Structure

```
internal/
  auth/
    handler.go       # Fiber handlers: login, register, refresh, logout, oauth callbacks, 2fa
    service.go       # Business logic: issue tokens, rotate session, verify TOTP
    repository.go    # GORM: sessions table CRUD
    jwt.go           # Sign / verify JWT using golang-jwt/jwt/v5
    password.go      # bcrypt helpers
    oauth.go         # goth provider setup
    totp.go          # pquerna/otp helpers
    dto.go           # LoginRequest, RegisterRequest, RefreshRequest, TOTPSetupResponse …
```

### Backend: JWT Claims

```go
// internal/auth/jwt.go
type Claims struct {
    UserID uint   `json:"sub"`
    Email  string `json:"email"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

func SignAccessToken(cfg *config.Config, user *model.User) (string, error) {
    claims := Claims{
        UserID: user.ID,
        Email:  user.Email,
        Role:   user.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            Subject:   strconv.Itoa(int(user.ID)),
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.JWT.AccessExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "wms",
        },
    }
    return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWT.Secret))
}
```

### Backend: JWT Middleware

```go
// internal/middleware/auth.go
func RequireAuth(cfg *config.Config) fiber.Handler {
    return func(c *fiber.Ctx) error {
        header := c.Get("Authorization")
        if !strings.HasPrefix(header, "Bearer ") {
            return response.Unauthorized(c, "missing token")
        }
        token, err := auth.VerifyAccessToken(cfg, strings.TrimPrefix(header, "Bearer "))
        if err != nil || !token.Valid {
            return response.Unauthorized(c, "invalid or expired token")
        }
        claims := token.Claims.(*auth.Claims)
        c.Locals("userID", claims.UserID)
        c.Locals("userRole", claims.Role)
        return c.Next()
    }
}

func RequireRole(roles ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        role := c.Locals("userRole").(string)
        for _, r := range roles {
            if r == role { return c.Next() }
        }
        return response.Forbidden(c, "insufficient permissions")
    }
}
```

### Frontend: Token Storage + Silent Refresh

```typescript
// src/lib/api/mutator.ts — extend interceptors for silent refresh
let isRefreshing = false;
let failedQueue: Array<{ resolve: (v: string) => void; reject: (e: unknown) => void }> = [];

axiosInstance.interceptors.response.use(
  (res) => res,
  async (error) => {
    const original = error.config;
    if (error.response?.status !== 401 || original._retry) {
      return Promise.reject(error);
    }
    original._retry = true;

    if (isRefreshing) {
      return new Promise((resolve, reject) => {
        failedQueue.push({ resolve, reject });
      }).then((token) => {
        original.headers.Authorization = `Bearer ${token}`;
        return axiosInstance(original);
      });
    }

    isRefreshing = true;
    const refreshToken = useAuthStore.getState().refreshToken;

    try {
      const { data } = await axios.post(`${process.env.NEXT_PUBLIC_API_URL}/auth/refresh`, {
        refresh_token: refreshToken,
      });
      const newToken = data.data.access_token;
      useAuthStore.getState().setTokens(newToken, data.data.refresh_token);
      failedQueue.forEach((p) => p.resolve(newToken));
      original.headers.Authorization = `Bearer ${newToken}`;
      return axiosInstance(original);
    } catch (e) {
      failedQueue.forEach((p) => p.reject(e));
      useAuthStore.getState().logout();
      return Promise.reject(e);
    } finally {
      isRefreshing = false;
      failedQueue = [];
    }
  }
);
```

### Frontend: Zustand Auth Store (with refresh token)

```typescript
// src/stores/authStore.ts
interface AuthState {
  accessToken: string | null;
  refreshToken: string | null;
  user: { id: number; name: string; email: string; role: string } | null;
  setTokens: (access: string, refresh: string) => void;
  setUser: (user: AuthState['user']) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      setTokens: (accessToken, refreshToken) => set({ accessToken, refreshToken }),
      setUser: (user) => set({ user }),
      logout: () => set({ accessToken: null, refreshToken: null, user: null }),
    }),
    { name: 'auth-storage' }
  )
);
```
## Authentication Architecture

### Current scope
- **Username + password** only (ships now)
- Schema and interfaces are designed to be provider-agnostic so OAuth and AD can be added without touching existing session or token logic

### Extensibility path
| Future provider | Package | Notes |
|---|---|---|
| Social OAuth (Google, GitHub…) | `markbates/goth` + `shareed2k/goth_fiber` | Add `providers/oauth.go` |
| Azure AD / Entra ID (cloud AD) | `markbates/goth` `azureadv2` provider | Same adapter as social OAuth — it's OIDC under the hood |
| On-premise Active Directory | `go-ldap/ldap` | Add `providers/ldap.go`; bind user credentials against LDAP |

Adding any provider = **new file under `internal/auth/providers/`**. Zero changes to session, token, or middleware logic.

---

### Package Responsibilities

| Package | Role | When |
|---|---|---|
| `golang-jwt/jwt/v5` | Sign/verify short-lived access tokens (15 min) | Now |
| `golang.org/x/crypto/bcrypt` | Hash passwords at cost=12 | Now |
| `markbates/goth` + `shareed2k/goth_fiber` | OAuth2 / OIDC — social login + Azure AD | Future |
| `go-ldap/ldap` | On-prem Active Directory LDAP bind | Future |
| GORM `sessions` table | DB-backed refresh tokens — revokable, rotatable | Now |

---

### DB Schema

The `users` table separates identity from credentials so OAuth/LDAP users have no `password_hash`:

```sql
-- internal/database/migrations/000001_create_users.up.sql
CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT,          -- NULL for OAuth/LDAP-only users
    display_name  TEXT,
    role          TEXT NOT NULL DEFAULT 'staff',
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);
```

The `sessions` table is provider-agnostic from day one:

```sql
-- internal/database/migrations/000002_create_sessions.up.sql
CREATE TABLE sessions (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,   -- SHA-256 of opaque 32-byte refresh token
    provider     TEXT NOT NULL DEFAULT 'password', -- 'password' | 'google' | 'azuread' | 'ldap'
    device_info  TEXT,
    ip_address   TEXT,
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at   TIMESTAMPTZ
);
CREATE INDEX ON sessions(user_id);
CREATE INDEX ON sessions(token_hash);
```

---

### AuthProvider Interface

Every login method implements this interface. The service calls it without knowing the provider type.

```go
// internal/auth/provider.go
type Identity struct {
    ProviderName string // "password" | "google" | "azuread" | "ldap"
    ExternalID   string // provider's user ID (empty for password)
    Username     string
    Email        string
    DisplayName  string
}

// Sentinel errors — handlers map these to HTTP status codes
var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrAccountDisabled    = errors.New("account is disabled")
)

type AuthProvider interface {
    Authenticate(ctx context.Context, credentials any) (*Identity, error)
    ProviderName() string
}
```

### Password Provider (ships now)

```go
// internal/auth/providers/password.go
type PasswordProvider struct{ userRepo repository.UserRepository }

type PasswordCredentials struct {
    Username string
    Password string
}

func (p *PasswordProvider) ProviderName() string { return "password" }

func (p *PasswordProvider) Authenticate(ctx context.Context, creds any) (*auth.Identity, error) {
    c := creds.(PasswordCredentials)
    user, err := p.userRepo.FindByUsername(ctx, c.Username)
    if err != nil {
        return nil, auth.ErrInvalidCredentials // don't leak "user not found"
    }
    if !user.IsActive {
        return nil, auth.ErrAccountDisabled
    }
    if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(c.Password)); err != nil {
        return nil, auth.ErrInvalidCredentials
    }
    return &auth.Identity{
        ProviderName: "password",
        Username:     user.Username,
        Email:        user.Email,
        DisplayName:  user.DisplayName,
    }, nil
}
```

### LDAP Provider stub (add for on-prem AD)

```go
// internal/auth/providers/ldap.go
type LDAPProvider struct{ cfg *config.LDAPConfig }

func (p *LDAPProvider) ProviderName() string { return "ldap" }

func (p *LDAPProvider) Authenticate(ctx context.Context, creds any) (*auth.Identity, error) {
    c := creds.(auth.PasswordCredentials)
    conn, err := ldap.DialURL(p.cfg.URL)
    if err != nil { return nil, err }
    defer conn.Close()

    // Simple bind — verifies credentials directly against AD
    bindDN := fmt.Sprintf(p.cfg.UserDNTemplate, c.Username) // "CN=%s,OU=Users,DC=corp,DC=example,DC=com"
    if err := conn.Bind(bindDN, c.Password); err != nil {
        return nil, auth.ErrInvalidCredentials
    }
    // Search for user attributes (email, display name)
    result, err := conn.Search(ldap.NewSearchRequest(
        p.cfg.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 1, 0, false,
        fmt.Sprintf("(sAMAccountName=%s)", ldap.EscapeFilter(c.Username)),
        []string{"mail", "displayName"}, nil,
    ))
    if err != nil || len(result.Entries) == 0 { return nil, auth.ErrInvalidCredentials }
    entry := result.Entries[0]
    return &auth.Identity{
        ProviderName: "ldap",
        Username:     c.Username,
        Email:        entry.GetAttributeValue("mail"),
        DisplayName:  entry.GetAttributeValue("displayName"),
    }, nil
}
```

### OAuth / Azure AD Provider stub (add for cloud AD or social login)

```go
// internal/auth/providers/oauth.go
// goth handles the redirect/callback dance; this maps goth.User → Identity
func GothUserToIdentity(u goth.User) *auth.Identity {
    return &auth.Identity{
        ProviderName: u.Provider, // "google" | "azureadv2" | "github"
        ExternalID:   u.UserID,
        Email:        u.Email,
        DisplayName:  u.Name,
    }
}
// OAuth routes: GET /api/v1/auth/oauth/:provider
//               GET /api/v1/auth/oauth/:provider/callback
// Both handled by goth_fiber — call AuthService.Login with GothUserToIdentity result
```

---

### Auth Service: Login (provider-agnostic)

```go
// internal/auth/service.go
func (s *AuthService) Login(ctx context.Context, provider AuthProvider, credentials any) (*dto.TokenResponse, error) {
    identity, err := provider.Authenticate(ctx, credentials)
    if err != nil {
        return nil, err // handler maps ErrInvalidCredentials → 401
    }

    user, err := s.repo.UpsertByIdentity(ctx, identity) // creates on first OAuth/LDAP login
    if err != nil { return nil, err }

    rawToken, tokenHash := generateRefreshToken() // crypto/rand 32 bytes, SHA-256 hash
    if err := s.repo.CreateSession(ctx, &model.Session{
        UserID:    user.ID,
        TokenHash: tokenHash,
        Provider:  identity.ProviderName,
        ExpiresAt: time.Now().UTC().Add(s.cfg.JWT.RefreshExpiry),
    }); err != nil { return nil, err }

    accessToken, err := signAccessToken(s.cfg, user)
    if err != nil { return nil, err }

    return &dto.TokenResponse{
        AccessToken:  accessToken,
        RefreshToken: rawToken,
        ExpiresIn:    int(s.cfg.JWT.AccessExpiry.Seconds()),
    }, nil
}
```

---

### JWT Claims & Middleware

```go
// internal/auth/jwt.go
type Claims struct {
    UserID uint   `json:"sub"`
    Email  string `json:"email"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

// internal/middleware/auth.go
func RequireAuth(cfg *config.Config) fiber.Handler {
    return func(c *fiber.Ctx) error {
        header := c.Get("Authorization")
        if !strings.HasPrefix(header, "Bearer ") {
            return response.Unauthorized(c, "missing token")
        }
        token, err := auth.VerifyAccessToken(cfg, strings.TrimPrefix(header, "Bearer "))
        if err != nil || !token.Valid {
            return response.Unauthorized(c, "invalid or expired token")
        }
        claims := token.Claims.(*auth.Claims)
        c.Locals("userID", claims.UserID)
        c.Locals("userRole", claims.Role)
        return c.Next()
    }
}

func RequireRole(roles ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        role := c.Locals("userRole").(string)
        for _, r := range roles { if r == role { return c.Next() } }
        return response.Forbidden(c, "insufficient permissions")
    }
}
```

---

### Auth Package Structure

```
internal/
  auth/
    provider.go        # AuthProvider interface + Identity struct + sentinel errors
    handler.go         # Fiber handlers: login, register, refresh, logout
    service.go         # Login(), Refresh(), Logout() — provider-agnostic
    repository.go      # sessions + users GORM queries
    jwt.go             # sign/verify JWT
    dto.go             # LoginRequest, RegisterRequest, TokenResponse
    providers/
      password.go      # ✅ ships now
      ldap.go          # 🔲 add for on-prem Active Directory
      oauth.go         # 🔲 add for OAuth2 / Azure AD OIDC
```

---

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

---

### Frontend: Zustand Auth Store

```typescript
// src/stores/authStore.ts
interface AuthState {
  accessToken: string | null;
  refreshToken: string | null;
  user: { id: number; username: string; email: string; role: string } | null;
  setTokens: (access: string, refresh: string) => void;
  setUser: (user: AuthState['user']) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      setTokens: (accessToken, refreshToken) => set({ accessToken, refreshToken }),
      setUser: (user) => set({ user }),
      logout: () => set({ accessToken: null, refreshToken: null, user: null }),
    }),
    { name: 'auth-storage' }
  )
);
```

### Frontend: Silent Refresh in Mutator

```typescript
// src/lib/api/mutator.ts — silent refresh on 401
let isRefreshing = false;
let failedQueue: Array<{ resolve: (v: string) => void; reject: (e: unknown) => void }> = [];

axiosInstance.interceptors.response.use(
  (res) => res,
  async (error) => {
    const original = error.config;
    if (error.response?.status !== 401 || original._retry) return Promise.reject(error);
    original._retry = true;

    if (isRefreshing) {
      return new Promise((resolve, reject) => failedQueue.push({ resolve, reject }))
        .then((token) => { original.headers.Authorization = `Bearer ${token}`; return axiosInstance(original); });
    }

    isRefreshing = true;
    try {
      const { data } = await axios.post(`${process.env.NEXT_PUBLIC_API_URL}/auth/refresh`, {
        refresh_token: useAuthStore.getState().refreshToken,
      });
      const newToken = data.data.access_token;
      useAuthStore.getState().setTokens(newToken, data.data.refresh_token);
      failedQueue.forEach((p) => p.resolve(newToken));
      original.headers.Authorization = `Bearer ${newToken}`;
      return axiosInstance(original);
    } catch (e) {
      failedQueue.forEach((p) => p.reject(e));
      useAuthStore.getState().logout();
      return Promise.reject(e);
    } finally {
      isRefreshing = false;
      failedQueue = [];
    }
  }
);
```

---

## CORS Configuration (Backend)

```go
// internal/middleware/cors.go
app.Use(cors.New(cors.Config{
    AllowOrigins:     viper.GetString("ALLOWED_ORIGINS"), // "http://localhost:3000"
    AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
    AllowHeaders:     "Origin,Content-Type,Authorization",
    AllowCredentials: true,
}))
```

---

## Environment Variables

### `.env.example` (Backend)
```env
APP_PORT=8080
APP_ENV=development

DB_HOST=localhost
DB_PORT=5432
DB_NAME=wms
DB_USER=postgres
DB_PASSWORD=secret
DB_SSLMODE=disable

JWT_SECRET=changeme-min-32-chars-in-prod
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d

# OAuth providers — add only those you enable
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GITHUB_CLIENT_ID=
GITHUB_CLIENT_SECRET=
OAUTH_CALLBACK_BASE=http://localhost:8080

ALLOWED_ORIGINS=http://localhost:3000
```

### `.env.local` (Frontend)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

---

## Code Generation Rules (for GitHub Copilot)

When generating code for this project, always follow these rules:

### E2E Type Safety Pipeline

```
Go structs (dto/)  →  swag init  →  backend/docs/swagger.json
                                              │
                                         pnpm generate (orval)
                                              │
                              ┌───────────────┴─────────────────┐
                    src/generated/model/        src/generated/*.hooks.ts
                    (TS types)                  (TanStack Query hooks)
                              │
                    schemas/*.ts  (Zod satisfies generated types)
```

### Frontend Rules
- Every page file must start with `'use client';`
- **Never** hand-write files inside `src/generated/` — run `pnpm generate` instead
- Import API hooks from `@/generated/*.hooks`, never write manual query hooks for API calls
- Import DTO types from `@/generated/model`, never duplicate them in `src/types/`
- Zod schemas in `src/schemas/` must use `satisfies z.ZodType<GeneratedType>` to stay in sync
- Use `useDebouncedValue` from `@mantine/hooks` for search inputs (300ms delay)
- `DataTable` must always have `fetching`, `totalRecords`, `page`, `onPageChange`, `recordsPerPage`, `onRecordsPerPageChange`
- Form submissions must use `react-hook-form` + `zodResolver` — never uncontrolled inputs
- Never store sensitive data in `sessionStorage`; use Zustand persist for tokens
- Use `notifications.show` from `@mantine/notifications` for success/error toasts

### Backend Rules
- Handler functions must be thin: parse → validate → call service → respond
- Never put business logic in handlers; never put DB queries in services
- All DB access goes through repository interfaces — services depend on the interface, not the impl
- Always use `c.Context()` when calling service methods (propagate Fiber's context)
- DTOs must use `validate` struct tags; call `validator.Validate(dto)` before processing
- Never expose raw `error.Error()` strings in API responses — log internally, return generic message
- **Every exported handler must have complete `swaggo` comments** — they are the source of truth for frontend types
- Every endpoint must declare `@Success` with a fully-typed response DTO (not `interface{}`)
- Every DTO field that is optional must be tagged `json:"field,omitempty"`
- Route registration lives in a dedicated `router` package/function, not in `main.go`
- Migrations are SQL files under `internal/database/migrations/` — never use `AutoMigrate` in production
- After changing any DTO or route, run `swag init` then `pnpm generate` (frontend) to propagate types

### Shared Rules
- All dates stored as UTC, serialized as ISO 8601 (`time.Time` / `string`)
- Soft deletes: use GORM `DeletedAt` (gorm.Model) — never hard delete user/order/product records
- IDs are `uint` on backend, `number` on frontend — no UUID unless explicitly required
