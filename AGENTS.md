# go-template-shrl — Agent Instructions

**Go module:** `go-template-shrl` · Go + Echo, DDD modular + CQRS, prinsip DDD / SOLID / KISS.

**Cursor rules:** `.cursor/rules/project-context.mdc` (always) · `ponytail.mdc` (always) · `health-check.mdc` (always) · `infra-vs-integration.mdc` (always)

## Wajib baca

- `docs/readme.md` — definisi folder docs (algorithm, architecture, commons, features, infra, integration)
- `docs/architecture/readme.md` — struktur modul, layer, aturan import
- `docs/commons/readme.md` — helper yang sudah ada (jangan tulis ulang)

## Endpoint baru

1. Kode di `internal/modules/<domain>/<feature>/` (domain · application/query|command · infrastructure/persistence · interface/http)
2. Register di `internal/route/route.go`
3. Update bersamaan: `api/contract/contract_api.json`, `api/postman/go-template-shrl.postman_collection.json`, `docs/features/<domain>/<feature>/` (salin dari `docs/features/_sample/`)
4. Perhitungan dipakai ≥ 2 fitur → `internal/shared/` + `docs/algorithm/`
5. "Koneksi ke A" → klasifikasikan dulu: teknologi (driver/protokol) → infra (`infras/`, `docs/infra/`); aplikasi lain (API bisnis) → integration (`internal/platform/<service>/`, `docs/integration/`) — `.cursor/rules/infra-vs-integration.mdc`
6. Infra / integration baru → **wajib** tambah check di `GET /health` (`healthDependencies` di `internal/route/health.go`) — `.cursor/rules/health-check.mdc`

## Commands

```powershell
cp .env.example .env
go run main.go server
go run main.go migrate up                 # migrations/*.sql (goose)
go run main.go migrate create <nama> sql
go test ./... -count=1
```

Dependency dirangkai manual di `internal/app/deps.go` (tidak ada Wire / code generation).
