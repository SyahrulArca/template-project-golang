# Commons

Service & utils yang umum dipakai lintas modul. Cek di sini **sebelum** menulis helper baru.

| Package | Path | Untuk apa |
|---|---|---|
| Response envelope | `internal/util/api` | Response sukses/error standar |
| App error | `internal/shared/apperror` | Error dengan HTTP status + `reason` stabil |
| Logger | `internal/util/logger` | Zap logger global + `request_id` dari context |
| Validator | `internal/util/validate` | `c.Validate(&req)` via tag `validate:"..."` |
| Middleware | `internal/middleware` | Request logger, timeout, rate limiter |
| Waktu WIB | `infras/timeutil.go` | `NowWIB()`, `FormatWIB()` |

## Response envelope — `internal/util/api`

Schema lengkap (success, failed, debug on/off): [`schema/responses.md`](./schema/responses.md) · JSON Schema: [`schema/responses.json`](./schema/responses.json) · aturan status HTTP: [`schema/http-code-rules.md`](./schema/http-code-rules.md).

**Debug mode:** `APP_DEBUG=true` menambah object `debug: { error, request_id }` di response error — berisi error asli yang di `message` di-mask jadi `Internal server error`. Selalu off bila `APP_ENV=production`.

Sukses:

```json
{ "success": true, "data": {}, "timestamp": "2026-12-02T12:00:00.000+07:00" }
```

Error:

```json
{
  "success": false,
  "status_code": 400,
  "message": "Invalid request payload",
  "reason": "request.invalid_payload",
  "errors": [{ "key": "age", "message": "harus bilangan lebih dari 0" }],
  "path": "/api/v1/foo",
  "timestamp": "2026-12-02T12:00:00.000+07:00"
}
```

| Fungsi | Status | Kapan |
|---|---|---|
| `api.OK(c, data)` | 200 | Sukses umum |
| `api.OKNull(c)` | 200 | Sukses, `data: null` eksplisit |
| `api.Created(c, data)` | 201 | Resource dibuat |
| `api.HandleError(c, err)` | dari `AppError` | **Default untuk semua error** di handler |
| `api.Fail(c, appErr)` | dari `AppError` | Sudah pegang `*AppError` |
| `api.FailStatus(c, status, msg, reason)` | custom | Error ad-hoc tanpa sentinel |

## App error — `internal/shared/apperror`

```go
var ErrFooNotFound = apperror.New(http.StatusNotFound, "Foo not found", "foo.not_found")

return nil, ErrFooNotFound                                   // sentinel apa adanya
return nil, apperror.ErrInternalServer.WithCause(err)        // ganti message, reason tetap
return nil, apperror.ErrInvalidPayload.WithFields(           // daftar field yang ditolak
	apperror.FieldError{Key: "age", Message: "wajib diisi"})
```

- `reason` format `<domain>.<snake_case>` dan **stabil** — client boleh bergantung padanya.
- `errors.Is(err, sentinel)` cocok berdasarkan `reason`.
- Sentinel umum: `ErrInternalServer`, `ErrInvalidPayload`, `ErrNotFound`, `ErrAuthUnauthorized`, `ErrAuthForbidden`. Error spesifik modul → `domain/errors.go` modul itu.

## Logger — `internal/util/logger`

```go
logger.WithCtx(ctx).Info("export done", zap.Int("rows", n))
```

Cara kerja lengkap & aturan level: [`../architecture/logging.md`](../architecture/logging.md). `WithCtx` otomatis menambah `request_id` (dari `X-Request-ID` atau UUID baru). Selalu teruskan `c.Request().Context()` ke layer bawah.

## Validator — `internal/util/validate`

```go
type CreateFooRequest struct {
	Name string `json:"name" validate:"required"`
}

if err := c.Bind(&req); err != nil { ... }
if err := c.Validate(&req); err != nil {
	return api.HandleError(c, err)
}
```

Mengembalikan `apperror.ErrInvalidPayload` (400 `request.invalid_payload`) dengan **semua** field yang gagal di `errors[]` — `key` = nama tag `json` (bukan nama field Go), `message` = terjemahan bahasa Inggris.

## Middleware — `internal/middleware` (package `midx`)

| Middleware | Global? | Catatan |
|---|---|---|
| `RequestLogger()` | ya | Log method/uri/status/latency/body; field `password,pin,token,secret` di-mask; multipart tidak dibaca |
| `RequestTimeout(d)` | ya | Context deadline dari `APP_CONTEXT_TIMEOUT` (detik; `0` = tanpa timeout) |
| `RateLimiter(cfg.App)` | per group | In-memory per IP (`RATE_LIMIT_RATE`, `RATE_LIMIT_BURST`); pasang di group `/api/v1` |

## Waktu — `infras/timeutil.go`

Semua `timestamp` response memakai WIB (`Asia/Jakarta`, fallback UTC+7) format `2006-01-02T15:04:05.000-07:00`.
