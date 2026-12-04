# go-template-shrl

Template service Go (Echo) — DDD modular + CQRS, base dari pola `kavanix-report-svc`. Endpoint bawaan: `GET /health`.

## Pakai template ini untuk project baru

```powershell
git clone <url-template> order-svc
cd order-svc
Remove-Item -Recurse -Force .git; git init       # mulai history baru
go run ./scripts/rename github.com/acme/order-svc
go mod tidy
go test ./... -count=1
```

`scripts/rename` mengganti module Go, nama service (`go-template-shrl` → `order-svc`), nama DB (`go_template_shrl` → `order_svc`), dan file Postman. Setelah itu folder `scripts/rename/` boleh dihapus.

## Quick start

```powershell
cp .env.example .env
go run main.go server
curl http://localhost:8080/health
```

Postgres & Redis opsional — `POSTGRES_HOST` / `REDIS_HOST` kosong = tidak dipakai. Kalau `POSTGRES_HOST` diisi, `POSTGRES_MAX_OPEN_CONNS` wajib > 0 dan DB harus bisa dihubungi, atau server tidak start. Detail: [`docs/infra/`](docs/infra/readme.md).

Pakai Postgres + Redis lokal:

```powershell
docker compose up -d postgres redis
# .env: POSTGRES_HOST=localhost, REDIS_HOST=localhost, REDIS_PASS=<isi>
go run main.go migrate up
go run main.go server
```

Semua di container (app + Postgres + Redis): `docker compose up -d --build`, migrasi: `docker compose run --rm app migrate up`.

## Commands

Tidak butuh `make` — semua perintah Go biasa (`Makefile` hanya alias).

| Command | Fungsi |
|---|---|
| `go run main.go server` | Jalankan server (`--env staging` → baca `staging.env`) |
| `go run main.go migrate up` · `down` · `status` | Migrasi Postgres dari `migrations/` |
| `go run main.go migrate create <nama> sql` | Buat file migrasi baru |
| `go test ./... -count=1` | Test |
| `gofmt -l . ; go vet ./...` | Lint (sama dengan CI) |

CI (`.github/workflows/ci.yml`): gofmt, `go vet`, `go test -race`, build.

## Dokumentasi

- [`docs/readme.md`](docs/readme.md) — definisi struktur docs
- [`docs/architecture/readme.md`](docs/architecture/readme.md) — DDD, SOLID, KISS + struktur folder
- [`docs/architecture/logging.md`](docs/architecture/logging.md) — cara kerja log
- [`docs/commons/readme.md`](docs/commons/readme.md) — helper umum
- [`api/contract/contract_api.json`](api/contract/contract_api.json) · [`api/postman/`](api/postman/)
- [`AGENTS.md`](AGENTS.md) — instruksi agent
