# Redis

**Kode:** `infras/redis.go` → `NewOptionalRedis` · dirangkai di `internal/app/deps.go` → `AppCtx.Redis` → `route.Deps.Redis` (`*redis.Client`, [`go-redis/v9`](https://github.com/redis/go-redis)).

## Status

| Aspek | Nilai |
|---|---|
| Wajib? | **Tidak** — server tetap start tanpa Redis, termasuk bila Redis down |
| Consumer saat ini | Belum ada |
| Nilai saat tidak tersedia | `nil` |

Redis diperlakukan sebagai **cache / pelengkap**: kalau hilang, fitur harus tetap jalan (lebih lambat). Data yang tidak boleh hilang → Postgres ([`postgres.md`](./postgres.md)).

## Env

| Variabel | Default | Keterangan |
|---|---|---|
| `REDIS_HOST` | — | Kosong = skip Redis |
| `REDIS_PORT` | `6379` | |
| `REDIS_PASS` | kosong | `requirepass` server |
| `REDIS_DB` | `0` | Index logical DB |

Pool koneksi pakai default go-redis (10 × `GOMAXPROCS`). Tambahkan env `REDIS_POOL_SIZE` hanya bila ada fitur yang terbukti butuh.

## Alur startup

```mermaid
flowchart TD
  A[config.NewConfig] --> B{REDIS_HOST terisi?}
  B -->|tidak| D[Redis = nil, lanjut start]
  B -->|ya| E[redis.NewClient] --> F{Ping OK?}
  F -->|tidak| G[log unavailable, close client] --> D
  F -->|ya| H[Redis = client]
```

Shutdown: cleanup dari `InitializeAppContext` memanggil `client.Close()` setelah Echo berhenti (`cmd/server.go`).

## Health check

| Nama check | `required` | Cara ping | Bila down |
|---|---|---|---|
| `redis` | `false` | `PING` (timeout 1 detik) | `/health` → `degraded` · tetap 200 |

Gagal sejak startup → `down` sampai app di-restart (client tidak dibuat ulang). Detail: [`../features/health/readme.md`](../features/health/readme.md).

## Cara pakai di modul

1. Teruskan `deps.Redis` dari `internal/route/route.go` lewat constructor.
2. **Wajib** guard `if client == nil` → fallback tanpa cache. Error Redis saat runtime juga → fallback + log, **bukan** 5xx.
3. Key prefix: `go-template-shrl:<feature>:<id>` — dokumentasikan di docs fitur.
4. Selalu set TTL; TTL baru → env baru di `.env.example` hanya saat fitur benar-benar memakainya.

```go
func (r *Repository) GetFoo(ctx context.Context, id string) (*model.FooRow, error) {
	key := "go-template-shrl:foo:" + id
	if r.cache != nil {
		if b, err := r.cache.Get(ctx, key).Bytes(); err == nil {
			var row model.FooRow
			if json.Unmarshal(b, &row) == nil {
				return &row, nil
			}
		}
	}
	row, err := r.findFooInDB(ctx, id)
	if err == nil && r.cache != nil {
		if b, err := json.Marshal(row); err == nil {
			_ = r.cache.Set(ctx, key, b, 5*time.Minute).Err()
		}
	}
	return row, err
}
```

## Docker Compose

`docker compose up -d redis` → Redis 7 di `${REDIS_PORT}` dengan `requirepass ${REDIS_PASS}`. Service `app` di compose otomatis pakai host `redis`.

## Troubleshooting

| Gejala | Tindakan |
|---|---|
| Log `redis: not configured, skipping` | Normal bila `REDIS_HOST` kosong |
| Log `redis: unavailable, skipping` | Cek host/port/password; server tetap jalan tanpa cache |
| `NOAUTH` / `WRONGPASS` | Samakan `REDIS_PASS` dengan `requirepass` |
| Redis baru hidup setelah app start | Client tidak dibuat ulang — restart app |
