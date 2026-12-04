# Logging

Cara kerja logging **saat ini** — dari startup sampai satu request selesai.

**Kode:** `internal/util/logger/logger.go` (zap global) · `internal/middleware/request_logger.go` (log per request) · `internal/app/app.go` (error handler, recover, init).

## Ringkas

| Aspek    | Nilai                                                                                                                       |
| -------- | --------------------------------------------------------------------------------------------------------------------------- |
| Library  | [zap](https://github.com/uber-go/zap) + [lumberjack](https://github.com/natefinch/lumberjack) (rotasi file)                 |
| Format   | JSON, satu baris per event                                                                                                  |
| Tujuan   | `logs/app.log` **dan** stdout (isi sama, level sama)                                                                        |
| Korelasi | `request_id` dari header `X-Request-ID` (atau UUID baru), ikut di semua log request itu dan dikembalikan di response header |
| Akses    | `logger.WithCtx(ctx)` (dengan `request_id`) · `logger.Log` (tanpa context)                                                  |

## 1. Dua fase logging

Logger zap baru di-init di `RunServer`, **setelah** `InitializeAppContext` membuat koneksi. Jadi log startup awal tidak lewat zap (sebelum `Init`, `logger.Log` = no-op, aman dipanggil tapi tidak menulis apa pun):

| Fase                                 | Siapa                                | Ditulis lewat                                     | Masuk `logs/app.log`? |
| ------------------------------------ | ------------------------------------ | ------------------------------------------------- | --------------------- |
| Load config                          | `cmd/server.go`                      | `fmt.Fprintln(os.Stderr)`                         | tidak                 |
| Koneksi Postgres / Redis             | `infras/*.go` (`internal/app/deps.go`) | `log.Printf` (std log, teks biasa)              | tidak                 |
| Startup gagal                        | `cmd/server.go`                      | `fmt.Fprintln(os.Stderr, "startup failed:", err)` | tidak                 |
| Server jalan (request, error, panic) | `logger.Init` → zap                  | JSON                                              | **ya**                |
| Shutdown (`SIGINT` / `SIGTERM`)      | `RunServer` → `logger.Sync()`        | `shutdown signal received` lalu flush buffer      | ya                    |
| Gagal listen (port terpakai)         | `RunServer`                          | `error "http server failed"` → exit 1             | ya                    |

Konsekuensi: masalah koneksi saat startup hanya terlihat di stdout/stderr (container log), bukan di file.

## 2. Konfigurasi

| Env               | Contoh                          | Efek                                                                                                                                                                         |
| ----------------- | ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `LOG_LEVEL`       | `debug`                         | `debug` · `info` · `warn` · `error` (case-insensitive). **Kosong / tidak dikenal = `info`.** Production: `info`.                                                              |
| `LOG_TIME_FORMAT` | `2006-01-02T15:04:05.000Z07:00` | Diisi → key waktu `timestamp` dengan layout Go ini. Kosong → key `ts` berisi epoch detik (float).                                                                            |
| `LOG_MAX_SIZE`    | `100`                           | MB per file sebelum dirotasi                                                                                                                                                 |
| `LOG_MAX_BACKUPS` | `3`                             | Jumlah file lama yang disimpan                                                                                                                                               |
| `LOG_MAX_AGE`     | `28`                            | Hari sebelum file lama dihapus                                                                                                                                               |

Rotasi: `logs/app.log` → `logs/app-<waktu>.log.gz` (di-compress). Path `logs/` relatif terhadap working directory dan di-`.gitignore`.

Field yang selalu ada: `level`, waktu (`timestamp`/`ts`), `caller` (file:line), `msg`. Stacktrace **tidak** otomatis ditambahkan untuk level error — hanya ada di log panic (field `stack`).

## 3. Lifecycle satu request

Urutan middleware (`internal/app/app.go`):

```
RequestLogger → Recover → RequestTimeout → CORS → [group middleware] → handler
      ▲                                                                  │
      └── c.Error(err) → HTTPErrorHandler ◄── error dikembalikan ────────┘
```

1. **RequestLogger** (paling luar) membaca `X-Request-ID` (atau buat UUID), menaruhnya di context + response header.
2. Body request disalin untuk log (lihat [§5](#5-body-request--masking)), lalu dikembalikan utuh ke handler.
3. Handler jalan. Log di dalam handler/application **harus** pakai `logger.WithCtx(ctx)` supaya membawa `request_id`.
4. Bila handler me-return error, RequestLogger langsung memanggil `c.Error(err)` → `HTTPErrorHandler` menulis response error **sebelum** log ditulis.
5. RequestLogger menulis **satu** baris `msg: "request"` dengan level dari status: **5xx → `error`**, **4xx → `warn`**, lainnya → `info`.

Contoh baris request:

```json
{
  "level": "info",
  "timestamp": "2026-12-02T23:55:28.123+07:00",
  "caller": "middleware/request_logger.go:115",
  "msg": "request",
  "request_id": "3f1c2a9e-...",
  "method": "POST",
  "uri": "/api/v1/foo?x=1",
  "status": 200,
  "latency": "12.3ms",
  "client_ip": "10.0.0.5",
  "user_agent": "curl/8.0",
  "body": "{\"name\":\"a\",\"password\":\"[PROTECTED]\"}"
}
```

| Field           | Isi                                                                                               |
| --------------- | ------------------------------------------------------------------------------------------------- |
| `method`, `uri` | `uri` termasuk query string apa adanya                                                            |
| `status`        | Status yang benar-benar diterima client (error & panic sudah dirender)                            |
| `latency`       | Durasi handler                                                                                    |
| `client_ip`     | `c.RealIP()` (`X-Forwarded-For` / `X-Real-IP` / remote addr)                                      |
| `user_agent`    |                                                                                                   |
| `body`          | Hanya bila ada body (lihat §5)                                                                    |

Penyebab error **tidak** ada di baris `request` — dicatat di baris terpisah (§4) dengan `request_id` yang sama.

## 4. Error & panic — apa yang tercatat

Untuk error `db down` yang berakhir 500 ke client (dijaga oleh `TestRequestLogger_logsRealStatusAndLevel`):

| Cara handler                                           | Baris log                                                          | `status` di log request |
| ------------------------------------------------------ | ------------------------------------------------------------------ | ----------------------- |
| **A.** `return api.HandleError(c, err)` (pola standar) | `error "request failed"` (`error`, `reason`) + `error request`     | `500`                   |
| **B.** `return err` (biarkan Echo)                     | sama dengan A (Echo → `HTTPErrorHandler` → `api.HandleError`)      | `500`                   |
| **C.** panic                                           | `error "panic recovered"` (+ `stack`) + `request failed` + `error request` | `500`           |
| **D.** `echo.HTTPError` (404 route, 405, dll.)         | `warn request`; `error "http error"` hanya bila `Internal` terisi  | sesuai kode             |
| **E.** `AppError` 4xx (`ErrNotFound`, validasi, ...)   | `warn request` saja                                                | `4xx`                   |

Aturan: **5xx selalu mencatat penyebab** di `api.fail` (`request failed`), jadi handler **tidak perlu** log manual sebelum `api.HandleError`. Cukup:

```go
out, err := h.query.Handle(ctx, req)
if err != nil {
	return api.HandleError(c, err)
}
```

Semua baris di satu request berbagi `request_id` yang sama → cari pakai itu.

## 5. Body request & masking

| Kondisi                                          | Perilaku                                                                                     |
| ------------------------------------------------ | -------------------------------------------------------------------------------------------- |
| `Content-Length` ≤ 0 / tidak diketahui (chunked) | Body **tidak** di-log                                                                        |
| `Content-Type: multipart/*`                      | Tidak dibaca sama sekali (upload aman)                                                       |
| Body > 1 MB                                      | Yang di-log hanya 1 MB pertama; handler tetap menerima body utuh                             |
| Body JSON object                                 | Key **level atas** `password`, `pin`, `token`, `secret` (case-insensitive) → `"[PROTECTED]"` |
| Body bukan JSON object (array, form, teks)       | Di-log **apa adanya**, tanpa masking                                                         |

**Tidak** di-mask: key bersarang (`{"user":{"password":...}}`), nama lain (`api_key`, `access_token`, `authorization`), query string di `uri`. Header **tidak** di-log sama sekali. Response body **tidak** di-log.

Tambah key sensitif → `sensitiveFields` di `internal/middleware/request_logger.go`.

## 6. Cara menulis log di kode

```go
logger.WithCtx(ctx).Info("export generated", zap.Int("rows", n), zap.String("format", "xlsx"))
logger.WithCtx(ctx).Warn("cache miss fallback", zap.Error(err))
logger.WithCtx(ctx).Error("query failed", zap.Error(err), zap.String("foo_id", id))
```

| Level   | Kapan                                                                                        |
| ------- | -------------------------------------------------------------------------------------------- |
| `Debug` | Detail untuk development (query params, hasil antara). Mati di production (`LOG_LEVEL=info`).|
| `Info`  | Event bisnis penting yang jarang (export selesai, job selesai). **Jangan** per-row/per-loop. |
| `Warn`  | Ada masalah tapi sudah ditangani (fallback cache, retry berhasil).                           |
| `Error` | Gagal dan berdampak ke response/data — selalu sertakan `zap.Error(err)`.                     |
| `Fatal` | Hanya di startup (proses berhenti, `defer`/cleanup **tidak** jalan).                         |

Aturan:

- Selalu `logger.WithCtx(ctx)` di dalam request — `logger.Log` hanya untuk kode di luar request (startup, goroutine background).
- Pakai field terstruktur (`zap.String`, `zap.Int`, `zap.Error`), **bukan** `fmt.Sprintf` ke message — supaya bisa di-filter.
- `msg` pendek & konstan (`"query failed"`), detail di field.
- Jangan log secret, token, password, atau data pribadi lengkap.
- Di test: `logger.Log` default no-op; untuk assert isi log pakai `zaptest/observer` (lihat `request_logger_test.go`).
- Penyebab 5xx sudah dicatat otomatis oleh `api.HandleError` — jangan log ulang error yang sama sebelum `return api.HandleError(...)`.

## 7. Celah yang diketahui (backlog)

| #   | Celah                                                 | Dampak                               | Arah perbaikan                                   |
| --- | ----------------------------------------------------- | ------------------------------------ | ------------------------------------------------ |
| 1   | Log startup (koneksi infra) lewat std `log`, tidak masuk file | Gagal koneksi tidak ada di `app.log` (tetap terlihat di stdout/container log) | Init logger sebelum `InitializeAppContext` |
| 2   | Masking hanya key level atas & 4 nama                 | Potensi bocor data sensitif          | Masking rekursif + daftar key diperluas          |
