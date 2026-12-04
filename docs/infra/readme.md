# Infra

Koneksi langsung ke **teknologi** lewat driver/protokolnya (DB, cache, broker, storage, SMTP, socket). Satu file per komponen. Konek ke aplikasi lain lewat API bisnisnya → [`../integration/`](../integration/readme.md); aturan klasifikasi: `.cursor/rules/infra-vs-integration.mdc`.

| Komponen | Peran | Wajib? | Bila gagal saat startup | `/health` | Docs |
|---|---|---|---|---|---|
| Postgres | Database utama | opsional (skip bila `POSTGRES_HOST` kosong) | dikonfigurasi tapi gagal → **server tidak start** | `postgres` · required (down → 503) | [`postgres.md`](./postgres.md) |
| Redis | Cache | opsional | di-skip, server tetap start | `redis` · optional (down → degraded) | [`redis.md`](./redis.md) |

Client dibuat di `infras/`, dirangkai manual di `InitializeAppContext` (`internal/app/deps.go`, termasuk cleanup), diteruskan ke modul lewat `route.Deps`, dan **wajib** didaftarkan di `healthDependencies` (`internal/route/health.go`) — aturan `.cursor/rules/health-check.mdc`.

Template file baru (`infra/<komponen>.md`): **status & wajib/opsional → env var → sizing/pool → alur startup & shutdown → health check (nama, required, cara ping) → cara pakai di modul → docker compose → troubleshooting**.
