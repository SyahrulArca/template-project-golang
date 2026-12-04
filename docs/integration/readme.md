# Integration

Koneksi project ini ke **aplikasi lain** lewat API bisnis milik mereka — internal maupun pihak ketiga. Konek ke teknologi lewat driver/protokol (DB, cache, broker, storage) → [`../infra/`](../infra/readme.md); aturan klasifikasi: `.cursor/rules/infra-vs-integration.mdc`. Satu file per service tujuan: `integration/<nama-service>.md`. Kode client: `internal/platform/<nama-service>/` (atau `infrastructure/` di modul bila hanya dipakai satu modul).

## Daftar

| Service | Jenis | Arah | `/health` | Docs |
|---|---|---|---|---|
| _(belum ada)_ | internal / third-party | outbound / inbound | `<nama>` · required / optional | |

Setiap service baru **wajib** punya check di `GET /health` (`healthDependencies` di `internal/route/health.go`) — aturan `.cursor/rules/health-check.mdc`.

## Template

```markdown
# <Nama Service>

## Ringkas
Tujuan integrasi, owner/kontak, jenis (internal / third-party), arah (outbound / inbound webhook).

## Env
| Variabel | Contoh | Keterangan |
|---|---|---|

## Auth
Header / token / signature yang dipakai, dan dari mana nilainya.

## Endpoint yang dipakai
| Method | Path | Dipakai oleh fitur | Catatan |
|---|---|---|---|

## Mapping data
Request/response eksternal → struct internal; field penting & satuan.

## Timeout, retry, fallback
Timeout per call, kebijakan retry (idempotent?), perilaku saat service down.

## Error mapping
| Error eksternal | `apperror` reason | HTTP ke client |
|---|---|---|

## Health check
| Nama check | `required` | Cara ping | Cache hasil |
|---|---|---|---|
| `<service>` | true / false | `GET /health` milik service / `HEAD` base URL / TCP dial | — / 30s (bila rate limit) |

## Kode
- `internal/platform/<service>/client.go`
```
