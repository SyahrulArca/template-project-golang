# Arsitektur

Base prinsip: **DDD** (struktur), **SOLID** (desain kode), **KISS** (cara memilih solusi). Referensi awal: pola `kavanix-report-svc` — Go + Echo, DDD modular + CQRS.

## Stack

| Kebutuhan | Pilihan                                            |
| --------- | -------------------------------------------------- |
| HTTP      | Echo v4                                            |
| CLI entry | Cobra (`go run main.go server` · `migrate`)        |
| Config    | Viper (`.env` + env var)                           |
| DI        | Manual, satu fungsi: `InitializeAppContext` (`internal/app/deps.go`) |
| Migrasi   | goose (`migrations/*.sql`) — [`../infra/postgres.md#migrasi-goose`](../infra/postgres.md#migrasi-goose) |
| Log       | Zap + Lumberjack (`logs/app.log` + stdout)         |
| Validasi  | go-playground/validator                            |
| Database  | Postgres via `pgx/v5` + `database/sql` — [`../infra/postgres.md`](../infra/postgres.md) |
| Cache     | Redis via `go-redis/v9` — [`../infra/redis.md`](../infra/redis.md) |

## 1. DDD — modular per bounded context

Setiap fitur hidup di `internal/modules/<domain>/<feature>/` dan **tidak** import isi modul lain.

```
internal/modules/<domain>/<feature>/
├── domain/                     # entity, value object, rules, domain errors — tanpa SQL/HTTP
├── application/
│   ├── command/                # write use case (side effect, transaction)
│   └── query/                  # read use case
├── infrastructure/
│   └── persistence/
│       ├── model/              # struct = baris tabel DB
│       └── repository.go       # implementasi SQL
└── interface/
    └── http/
        ├── dto/                # request/response JSON
        └── handler.go          # bind → panggil application → api.OK / api.HandleError
```

Aliran dependensi (panah = boleh import):

```
interface/http ──► application ──► domain
                        ▲
infrastructure/persistence ──► domain   (implement interface milik application)
```

### CQRS

- **Query** (read-only) di `application/query/`, **command** (write) di `application/command/`.
- Interface repository didefinisikan **inline** di file handler query/command yang memakainya (consumer-owned interface), bukan package `ports/` terpisah.

```go
// internal/modules/foo/application/query/get_foo.go
type FooReader interface {
	FindByID(ctx context.Context, id string) (*model.FooRow, error)
}

type GetFooHandler struct{ reader FooReader }

func NewGetFooHandler(r FooReader) *GetFooHandler { return &GetFooHandler{reader: r} }

func (h *GetFooHandler) Handle(ctx context.Context, id string) (*domain.Foo, error) {
	row, err := h.reader.FindByID(ctx, id)
	// map row → domain
}
```

### Model ≠ DTO

Row DB (`persistence/model`), domain object (`domain`), dan JSON HTTP (`interface/http/dto`) adalah tiga tipe terpisah. Mapping dilakukan di boundary — perubahan kolom DB tidak bocor ke kontrak API.

## 2. SOLID — versi praktis di Go

| Prinsip                       | Penerapan di project ini                                                                                        |
| ----------------------------- | --------------------------------------------------------------------------------------------------------------- |
| **S** — Single Responsibility | Handler HTTP hanya bind/validate/response; SQL hanya di `persistence`; aturan bisnis di `domain`/`application`. |
| **O** — Open/Closed           | Fitur baru = modul baru + 1 baris register di `internal/route/route.go`; tidak mengubah modul lain.             |
| **L** — Liskov                | Semua implementasi repository (SQL, mock test) memenuhi kontrak interface yang sama tanpa perilaku kejutan.     |
| **I** — Interface Segregation | Interface kecil, didefinisikan di sisi consumer, hanya method yang dipakai use case itu.                        |
| **D** — Dependency Inversion  | Application bergantung pada interface; implementasi konkret di-inject lewat constructor (`deps.go` / `route.go`). |

## 3. KISS — aturan memilih solusi

Urutan sebelum menulis kode (berhenti di anak tangga pertama yang cukup):

1. Perlu dibangun sama sekali? (YAGNI)
2. Sudah ada di codebase? Pakai ulang (`docs/commons/`).
3. Standard library cukup?
4. Dependency yang sudah terpasang cukup?
5. Baru tulis kode minimum yang bekerja.

Konsekuensi:

- Tidak ada abstraksi "jaga-jaga". Duplikasi kecil lebih baik daripada import silang modul.
- Ekstrak ke `internal/shared/` hanya bila logika identik dipakai **≥ 2 modul** (dan dokumentasikan di `docs/algorithm/` bila itu perhitungan).
- Shortcut yang disengaja dengan batas jelas diberi komentar `ponytail:` berisi batas & jalur upgrade.

## Struktur project

```
.
├── main.go / cmd/              # cobra: `server`, `migrate`
├── config/                     # struct config dari env (Viper)
├── infras/                     # client teknologi/infra (postgres, redis, waktu WIB) — docs/infra
├── migrations/                 # file SQL goose
├── scripts/rename/             # rename module setelah clone template
├── internal/
│   ├── app/                    # deps.go (rangkai dependency) + app.go (Echo, middleware global, shutdown)
│   ├── route/                  # mount semua route + middleware group
│   ├── middleware/             # request logger, timeout, rate limit
│   ├── platform/<service>/     # client integration ke aplikasi lain (dibuat saat ada) — docs/integration
│   ├── shared/                 # pure logic lintas modul (apperror, algoritma bersama)
│   ├── util/                   # api envelope, logger, validator
│   └── modules/<domain>/<feature>/
├── api/
│   ├── contract/contract_api.json
│   └── postman/*.postman_collection.json
└── docs/
```

## Aturan import

```
modul A application → modul A persistence/domain, internal/shared, internal/util   ✅
modul A            → modul B (apa pun)                                              ❌
internal/shared    → internal/modules                                               ❌
domain             → SQL / Echo / DTO                                               ❌
```

## Lifecycle request

```
Echo → RequestLogger (X-Request-ID) → Recover → RequestTimeout → CORS
     → [group middleware: RateLimiter, auth, ...] → handler modul → api envelope
```

Error dari handler: kembalikan `*apperror.AppError` → `api.HandleError` → envelope error standar. Error non-AppError → 500 `internal.server_error`.

Detail log per request, `request_id`, level, dan masking: [`logging.md`](./logging.md).

## Checklist modul / endpoint baru

1. Buat `internal/modules/<domain>/<feature>/` sesuai struktur di atas.
2. Register di `internal/route/route.go` (group `/api/v1` + middleware yang tepat).
3. Client baru yang perlu di-share (infra/integration) → buat di `InitializeAppContext` (`internal/app/deps.go`) + cleanup-nya, lalu field di `AppCtx` dan `route.Deps`. Repository/handler modul cukup di-`New...` di `route.go`.
4. Butuh tabel baru → `go run main.go migrate create <nama> sql`.
5. Update `api/contract/contract_api.json` + Postman + `docs/features/<domain>/<feature>/`.
6. Unit test untuk domain/application (mock repository via interface inline).
