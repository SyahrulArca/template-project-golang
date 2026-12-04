# HTTP Status Code Rules

Referensi lengkap **status mana yang dipakai, kapan, dan pasangan `reason`-nya**. Bentuk body: [`responses.md`](./responses.md) · [`responses.json`](./responses.json).

**Kode:** konstanta `net/http` (`http.StatusXxx`) — jangan tulis angka literal. Sentinel umum: `internal/shared/apperror/apperror.go`; sentinel modul: `internal/modules/<domain>/<feature>/domain/errors.go`.

## Prinsip

1. **Status HTTP = kategori, `reason` = detail.** Client bercabang pakai `reason`; status dipakai proxy, monitoring, dan retry policy.
2. **Body selalu konsisten dengan status.** 2xx ⇔ `success: true`; 4xx/5xx ⇔ `success: false` dan `status_code` = HTTP status. **Dilarang** `200` dengan `success: false`.
3. **4xx = kesalahan client** (perbaiki request lalu kirim ulang). **5xx = kesalahan server/dependensi** (client boleh retry).
4. **Satu `reason` = satu status.** `reason` yang sama tidak boleh muncul dengan status berbeda.
5. **Pakai set status di dokumen ini saja.** Status lain butuh alasan tertulis di `docs/architecture/`.
6. **Jangan bocorkan detail internal** di `message` 5xx; detail hanya di log dan `debug` (lihat [Debug mode](./responses.md#3-debug-mode)).

## Ringkasan status yang dipakai

| Status | Nama                   | Kategori | Sentinel / sumber                                         | `reason` default                                       | Client boleh retry?           |
| ------ | ---------------------- | -------- | --------------------------------------------------------- | ------------------------------------------------------ | ----------------------------- |
| 200    | OK                     | sukses   | `api.OK`, `api.OKNull`                                    | —                                                      | —                             |
| 201    | Created                | sukses   | `api.Created`                                             | —                                                      | —                             |
| 400    | Bad Request            | client   | `apperror.ErrInvalidPayload`                              | `request.invalid_payload`                              | tidak, perbaiki request       |
| 401    | Unauthorized           | client   | `apperror.ErrAuthUnauthorized`                            | `auth.unauthorized`                                    | setelah kredensial diperbaiki |
| 403    | Forbidden              | client   | `apperror.ErrAuthForbidden`                               | `auth.forbidden`                                       | tidak                         |
| 404    | Not Found              | client   | `apperror.ErrNotFound` · Echo (route)                     | `resource.not_found` · `http.error`                    | tidak                         |
| 405    | Method Not Allowed     | client   | Echo                                                      | `http.error`                                           | tidak                         |
| 409    | Conflict               | client   | modul (`apperror.New`)                                    | `<domain>.conflict` / `<domain>.already_exists`        | setelah ambil state terbaru   |
| 413    | Payload Too Large      | client   | Echo `BodyLimit` (bila dipasang)                          | `http.error`                                           | tidak, kecilkan body          |
| 415    | Unsupported Media Type | client   | Echo bind                                                 | `http.error`                                           | tidak                         |
| 422    | Unprocessable Entity   | client   | modul (`apperror.New`)                                    | `<domain>.<aturan>`                                    | tidak                         |
| 429    | Too Many Requests      | client   | `midx.RateLimiter`                                        | `http.rate_limited`                                    | ya, dengan backoff            |
| 500    | Internal Server Error  | server   | `apperror.ErrInternalServer` · error non-AppError · panic | `internal.server_error`                                | ya, terbatas                  |
| 502    | Bad Gateway            | server   | modul / platform (`apperror.New`)                         | `<service>.unavailable` / `<service>.invalid_response` | ya, dengan backoff            |
| 503    | Service Unavailable    | server   | modul / platform (`apperror.New`)                         | `<dependency>.unavailable`                             | ya, dengan backoff            |
| 504    | Gateway Timeout        | server   | modul / platform (`apperror.New`)                         | `<service>.timeout`                                    | ya, dengan backoff            |

Tidak dipakai: **204** (selalu kirim envelope — pakai `api.OKNull`), **3xx** (API tidak redirect), **418/451/dll.**

---

## 2xx — Sukses

### 200 OK

- **Pakai:** GET berhasil; POST/PUT/PATCH/DELETE yang tidak membuat resource baru; POST yang sifatnya query (report, export, preview).
- **Data kosong** tetap 200: list → `data: []`, single nullable → `api.OKNull` (`data: null`). Data kosong **bukan** 404.
- **Helper:** `api.OK(c, data)` · `api.OKNull(c)`.

### 201 Created

- **Pakai:** request **membuat** resource baru dan `data` berisi resource tersebut (minimal ID-nya).
- **Jangan:** untuk POST yang hanya menghitung/mengambil data → 200.
- **Helper:** `api.Created(c, data)`.

---

## 4xx — Kesalahan client

### 400 Bad Request

- **Pakai:** request tidak bisa diproses karena **bentuknya** salah — JSON rusak, tipe salah, field wajib kosong, format tanggal salah, gagal `validate:"..."`.
- **Wajib** isi `errors[]` bila kesalahan per field: `apperror.ErrInvalidPayload.WithFields(...)`.
- **Bukan 400:** bentuk request benar tapi ditolak aturan bisnis → **422**.

```go
if err := c.Bind(&req); err != nil {
	return api.Fail(c, apperror.ErrInvalidPayload.WithCause(err))
}
if err := c.Validate(&req); err != nil {
	return api.HandleError(c, err) // sudah ErrInvalidPayload + errors[] per field
}
```

### 401 Unauthorized

- **Pakai:** **identitas** tidak ada atau tidak valid — header auth kosong, token/API key salah, token expired.
- **Bukan 401:** identitas valid tapi tidak punya hak → **403**.
- `reason` spesifik disarankan: `auth.token_missing`, `auth.token_expired`, `auth.key_invalid`.

### 403 Forbidden

- **Pakai:** identitas valid, tapi **tidak berhak** atas aksi/resource ini (role, scope, tenant berbeda, akun nonaktif).
- **Sembunyikan keberadaan resource?** Bila mengetahui resource itu ada sudah merupakan bocoran (mis. data tenant lain), jawab **404** — putuskan per fitur dan tulis di `domain/rules.md`.

### 404 Not Found

- **Pakai:** resource yang dirujuk **path/ID** tidak ada (atau soft-deleted). Route yang tidak terdaftar otomatis 404 dari Echo (`http.error`).
- **Bukan 404:** hasil list/filter kosong → **200** `data: []`.
- `reason` spesifik disarankan per resource: `foo.not_found`, bukan selalu `resource.not_found`.

### 405 Method Not Allowed

- Otomatis dari Echo bila path ada tapi method tidak terdaftar. Tidak perlu dibuat manual.

### 409 Conflict

- **Pakai:** request bentrok dengan **state saat ini** — duplikat unique key, versi/optimistic lock tidak cocok, status sudah berubah (mis. approve dokumen yang sudah di-approve).
- **Bukan 409:** pelanggaran aturan bisnis yang tidak terkait state konkuren → **422**.

```go
var ErrFooAlreadyExists = apperror.New(http.StatusConflict, "Foo already exists", "foo.already_exists")
```

### 413 Payload Too Large · 415 Unsupported Media Type

- Dihasilkan Echo (body limit / `Content-Type` tidak didukung saat bind). Biarkan lewat `HTTPErrorHandler` (`http.error`); tidak perlu sentinel.

### 422 Unprocessable Entity

- **Pakai:** request **valid secara bentuk**, tapi ditolak **aturan bisnis** — tanggal akhir < tanggal awal, periode melebihi batas, saldo tidak cukup, transisi status tidak diizinkan.
- Rujuk ID aturan di `features/.../domain/rules.md` pada dokumentasi `reason`-nya.

```go
var ErrFooPeriodTooLong = apperror.New(http.StatusUnprocessableEntity, "Period exceeds 31 days", "foo.period_too_long")
```

### 429 Too Many Requests

- Otomatis dari `midx.RateLimiter` (per IP, `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST`). Client wajib backoff sebelum retry.

---

## 5xx — Kesalahan server

### 500 Internal Server Error

- **Pakai:** bug / kondisi tak terduga di service ini — error SQL, nil pointer, panic (ditangkap Recover middleware).
- **Default** untuk semua error non-`AppError` di `api.HandleError`. Jangan return 500 untuk kesalahan input.
- `message` tetap generik; error asli → log + `debug.error` (debug mode).

### 502 Bad Gateway

- **Pakai:** service lain (lihat `docs/integration/`) membalas **error atau response tidak valid**.
- `reason`: `<service>.unavailable` (balas 5xx / koneksi gagal), `<service>.invalid_response` (body tidak sesuai kontrak).

### 503 Service Unavailable

- **Pakai:** **dependensi infra milik sendiri** (lihat `docs/infra/`) tidak siap — DB pool belum terkonfigurasi, Redis wajib tapi down, sedang maintenance.
- Bila komponen itu opsional (mis. Redis cache) → **jangan** error, jalankan fallback.

### 504 Gateway Timeout

- **Pakai:** panggilan ke service lain **melewati timeout**. Timeout request sendiri (`APP_CONTEXT_TIMEOUT`) yang memotong query DB → tetap **500** kecuali dibedakan eksplisit.

---

## Pohon keputusan

```
Request sukses?
├─ ya → bikin resource baru? → 201 : 200
└─ tidak
   ├─ salah client?
   │  ├─ bentuk/format/validasi field salah ............ 400
   │  ├─ identitas tidak ada / tidak valid ............. 401
   │  ├─ identitas valid, tidak berhak ................. 403
   │  ├─ resource di path/ID tidak ada ................. 404
   │  ├─ bentrok dengan state saat ini / duplikat ...... 409
   │  ├─ valid bentuk, ditolak aturan bisnis ........... 422
   │  └─ kebanyakan request ............................ 429
   └─ salah server?
      ├─ bug / tak terduga di service ini .............. 500
      ├─ service lain balas error / response aneh ...... 502
      ├─ infra sendiri tidak siap ...................... 503
      └─ service lain timeout .......................... 504
```

## Kesalahan umum

| Salah                                       | Benar                                   |
| ------------------------------------------- | --------------------------------------- |
| `200` + `success: false`                    | Status 4xx/5xx yang sesuai              |
| List kosong → `404`                         | `200` + `data: []`                      |
| Validasi field gagal → `422`                | `400` + `errors[]`                      |
| Aturan bisnis gagal → `400`                 | `422` + `reason` spesifik               |
| Token valid tapi role kurang → `401`        | `403`                                   |
| Error SQL → `400`                           | `500` (input user tidak salah)          |
| Service lain down → `500`                   | `502` / `504`                           |
| Angka literal `c.JSON(404, ...)`            | `apperror` sentinel + `api.HandleError` |
| `reason` sama, status beda di endpoint lain | Satu `reason` = satu status             |

## Checklist error baru di modul

1. Tentukan status lewat [pohon keputusan](#pohon-keputusan).
2. Buat sentinel di `domain/errors.go`: `apperror.New(http.StatusXxx, "<pesan>", "<domain>.<snake_case>")`.
3. Return dari application layer; handler cukup `api.HandleError(c, err)`.
4. Dokumentasikan di tabel error `docs/features/<domain>/<feature>/api/contract.md` + `api/contract/contract_api.json`.
5. Tambah contoh body di `api/examples/error_<reason>.json` bila perlu.
