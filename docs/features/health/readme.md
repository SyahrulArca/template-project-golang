# Health check

Cek proses hidup **dan** koneksi ke Postgres & Redis. Dipakai load balancer / orchestrator / monitoring.

**Kode:** `internal/route/health.go` → `healthDependencies` (daftar check) + `healthCheckHandler` · test `health_test.go`

## Kontrak

`GET /health` — tanpa auth, tanpa rate limit, sengaja **tanpa** envelope `success/data` supaya probe sederhana.

```json
{
  "status": "healthy",
  "service": "go-template-shrl",
  "checks": {
    "postgres": { "status": "up", "latency": "1.2ms" },
    "redis": { "status": "disabled" }
  }
}
```

| Field | Nilai |
|---|---|
| `status` | `healthy` · `degraded` · `unhealthy` (lihat aturan di bawah) |
| `service` | env `APP_NAME` (fallback `go-template-shrl`) |
| `checks.<dep>.status` | `up` · `down` · `disabled` |
| `checks.<dep>.latency` | Durasi ping (Go duration), ada bila ping dijalankan |
| `checks.<dep>.error` | Penyebab `down` — **hanya saat debug mode** (`APP_DEBUG=true`, non-production), karena bisa berisi host internal |

## Aturan status

| Postgres | Redis | `status` | HTTP | Alasan |
|---|---|---|---|---|
| `up` / `disabled` | `up` / `disabled` | `healthy` | 200 | |
| `up` / `disabled` | `down` | `degraded` | 200 | Redis hanya cache — service tetap melayani, lebih lambat |
| `down` | apa pun | `unhealthy` | **503** | Postgres sumber data — request yang butuh DB akan gagal |

| `status` dependency | Kapan |
|---|---|
| `disabled` | `POSTGRES_HOST` / `REDIS_HOST` kosong |
| `down` | Ping gagal / > 1 detik, **atau** sudah gagal sejak startup (Redis di-skip saat startup → tetap `down` sampai app restart) |
| `up` | Ping berhasil dalam 1 detik |

Setiap request `/health` melakukan ping sungguhan (masing-masing timeout 1 detik, berurutan → maksimum ±2 detik).

## Menambah check (wajib untuk infra / integration baru)

Aturan lengkap: `.cursor/rules/health-check.mdc`. Singkatnya, tambah 1 entry di `healthDependencies` (`internal/route/health.go`):

```go
{name: "rabbitmq", required: false, configured: cfg.RabbitMQ.URL != "", ping: mqPing},
```

| `required` | Bila down |
|---|---|
| `true` — sumber data, sebagian besar request gagal tanpanya | `unhealthy` · 503 |
| `false` — pelengkap / ada fallback | `degraded` · 200 |

Lalu: test di `health_test.go`, contoh response di dokumen ini, `contract_api.json`, Postman, dan bagian **Health check** di `docs/infra/` / `docs/integration/` terkait.

| Check saat ini | `required` |
|---|---|
| `postgres` | `true` |
| `redis` | `false` |

## Pemakaian probe

- **Readiness / load balancer:** pakai `/health` apa adanya — instance dengan Postgres down (503) dikeluarkan dari rotasi.
- **Liveness (Kubernetes):** hati-hati, 503 saat Postgres down akan membuat **semua** pod di-restart padahal masalahnya di DB. Untuk liveness cukup cek TCP port, atau terima 503 sebagai hidup.
- Interval probe wajar ≥ 5 detik; tiap probe memakai 1 koneksi pool Postgres sebentar.

## Contoh

Postgres down (debug off):

```json
{
  "status": "unhealthy",
  "service": "go-template-shrl",
  "checks": {
    "postgres": { "status": "down", "latency": "1.0003s" },
    "redis": { "status": "up", "latency": "310µs" }
  }
}
```

Redis gagal sejak startup (debug on):

```json
{
  "status": "degraded",
  "service": "go-template-shrl",
  "checks": {
    "postgres": { "status": "up", "latency": "1.1ms" },
    "redis": { "status": "down", "error": "not connected since startup" }
  }
}
```
