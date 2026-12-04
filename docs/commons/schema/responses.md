# Base API Response

Versi baca-manusia dari [`responses.json`](./responses.json) (JSON Schema draft 2020-12). Kalau berubah, update **keduanya**.

**Kode:** `internal/util/api/api_response.go` · error: `internal/shared/apperror`

> **Status HTTP mana yang dipakai dan kapan:** baca [`http-code-rules.md`](./http-code-rules.md) sebelum membuat endpoint atau error baru.

Berlaku untuk semua endpoint `/api/v1/*`. **Pengecualian:** `GET /health` sengaja tanpa envelope → `{ "status", "service", "checks" }`, lihat [`../../features/health/readme.md`](../../features/health/readme.md).

## Ringkas

| Kondisi          | HTTP      | `success` | Field                                                                          |
| ---------------- | --------- | --------- | ------------------------------------------------------------------------------ |
| Sukses           | 2xx       | `true`    | `data`, `timestamp`                                                            |
| Gagal            | 4xx / 5xx | `false`   | `status_code`, `message`, `reason`, `errors`?, `details`?, `path`, `timestamp` |
| Gagal + debug on | 4xx / 5xx | `false`   | semua field gagal **+** `debug`                                                |

`?` = hanya muncul bila diisi.

## 1. Success (2xx)

| Field       | Tipe    | Wajib | Keterangan                                                                                  |
| ----------- | ------- | ----- | ------------------------------------------------------------------------------------------- |
| `success`   | boolean | ya    | Selalu `true`                                                                               |
| `data`      | any     | tidak | Payload endpoint (object / array / `null`). Tidak muncul bila nil, kecuali via `api.OKNull` |
| `timestamp` | string  | ya    | Waktu server, WIB — lihat [Timestamp](#timestamp)                                           |

| Helper                 | HTTP | Catatan                |
| ---------------------- | ---- | ---------------------- |
| `api.OK(c, data)`      | 200  |                        |
| `api.Created(c, data)` | 201  |                        |
| `api.OKNull(c)`        | 200  | `data: null` eksplisit |

Bentuk success **sama persis** untuk debug on maupun off.

```json
{
  "success": true,
  "data": { "id": "foo-001", "name": "Foo Pertama" },
  "timestamp": "2026-12-02T12:00:00.000+07:00"
}
```

## 2. Failed (4xx / 5xx)

| Field         | Tipe                        | Wajib | Keterangan                                                                        |
| ------------- | --------------------------- | ----- | --------------------------------------------------------------------------------- |
| `success`     | boolean                     | ya    | Selalu `false`                                                                    |
| `status_code` | integer                     | ya    | Sama dengan HTTP status (400–599)                                                 |
| `message`     | string                      | ya    | Pesan untuk manusia — **boleh berubah**, jangan dipakai untuk logic               |
| `reason`      | string                      | ya\*  | Kode stabil `<domain>.<snake_case>` — **ini yang dipakai client untuk branching** |
| `errors`      | [FieldError](#fielderror)[] | tidak | Field input yang ditolak (`apperror.WithFields`)                                  |
| `details`     | object                      | tidak | Konteks bebas dari `api.FailWithDetails`                                          |
| `path`        | string                      | ya    | URL path request, tanpa query string                                              |
| `timestamp`   | string                      | ya    | WIB                                                                               |
| `debug`       | [DebugInfo](#debuginfo)     | tidak | **Hanya** saat debug mode on                                                      |

\* kosong hanya bila handler memanggil `api.FailStatus` tanpa reason — hindari.

| Helper                                   | Kapan                                                                                |
| ---------------------------------------- | ------------------------------------------------------------------------------------ |
| `api.HandleError(c, err)`                | Default. `*AppError` → status & reason-nya; error lain → 500 `internal.server_error` |
| `api.Fail(c, appErr)`                    | Sudah pegang `*apperror.AppError`                                                    |
| `api.FailStatus(c, status, msg, reason)` | Error ad-hoc tanpa sentinel                                                          |
| `api.FailWithDetails(...)`               | Sama + `details`                                                                     |

### `reason` bawaan

| `reason`                  | HTTP   | Sumber                                                |
| ------------------------- | ------ | ----------------------------------------------------- |
| `internal.server_error`   | 500    | `apperror.ErrInternalServer`, error non-AppError      |
| `request.invalid_payload` | 400    | `apperror.ErrInvalidPayload`                          |
| `resource.not_found`      | 404    | `apperror.ErrNotFound`                                |
| `auth.unauthorized`       | 401    | `apperror.ErrAuthUnauthorized`                        |
| `auth.forbidden`          | 403    | `apperror.ErrAuthForbidden`                           |
| `http.error`              | sesuai | Error dari Echo (route tidak ada, method salah, dll.) |
| `http.rate_limited`       | 429    | `midx.RateLimiter`                                    |

Reason khusus modul → `internal/modules/<domain>/<feature>/domain/errors.go`, didokumentasikan di `docs/features/.../api/contract.md`. Pemilihan status untuk reason baru (409, 422, 502, 503, 504, ...) → [`http-code-rules.md`](./http-code-rules.md).

### Contoh — validasi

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

## 3. Debug mode

|                              | Debug **off**                                 | Debug **on**                                     |
| ---------------------------- | --------------------------------------------- | ------------------------------------------------ |
| Aktif bila                   | default; **selalu** saat `APP_ENV=production` | `APP_DEBUG=true` **dan** `APP_ENV != production` |
| Response success             | sama                                          | sama                                             |
| Response error               | tanpa `debug`                                 | + object `debug`                                 |
| `message` error non-AppError | `Internal server error`                       | `Internal server error` (tidak berubah)          |
| Raw error                    | hanya di log                                  | di `debug.error`                                 |

Debug mode **tidak mengubah** field lain — client yang lolos di debug on pasti lolos di debug off.

**Debug off:**

```json
{
  "success": false,
  "status_code": 500,
  "message": "Internal server error",
  "reason": "internal.server_error",
  "path": "/api/v1/foo/123",
  "timestamp": "2026-12-02T12:00:00.000+07:00"
}
```

**Debug on:**

```json
{
  "success": false,
  "status_code": 500,
  "message": "Internal server error",
  "reason": "internal.server_error",
  "path": "/api/v1/foo/123",
  "timestamp": "2026-12-02T12:00:00.000+07:00",
  "debug": {
    "error": "dial tcp 127.0.0.1:3306: connect: connection refused",
    "request_id": "3f1c2a9e-0000-4000-8000-000000000001"
  }
}
```

## Tipe pendukung

### FieldError

| Field     | Tipe   | Keterangan                   |
| --------- | ------ | ---------------------------- |
| `key`     | string | Nama field JSON yang ditolak |
| `message` | string | Alasan ditolak               |

### DebugInfo

| Field        | Tipe   | Wajib | Keterangan                                                |
| ------------ | ------ | ----- | --------------------------------------------------------- |
| `error`      | string | ya    | `err.Error()` asli — SQL, network, dll.                   |
| `request_id` | string | tidak | Sama dengan header `X-Request-ID`; cari di `logs/app.log` |

Jangan dipakai client untuk logic — field ini tidak ada di production.

### Timestamp

String WIB (`Asia/Jakarta`, fallback UTC+7), format Go `2006-01-02T15:04:05.000-07:00`, contoh `2026-12-02T12:00:00.000+07:00`. Sumber: `infras.FormatWIB(infras.NowWIB())`.
