# Postgres

**Kode:** `infras/postgres.go` → `NewOptionalPostgres` · config `config/config.go` (`Postgres`, `DSN()`) · dirangkai di `internal/app/deps.go` → `AppCtx.Postgres` → `route.Deps.Postgres` (`*sql.DB`).

**Driver:** [`pgx/v5`](https://github.com/jackc/pgx) lewat `database/sql` (`pgx/v5/stdlib`, nama driver `"pgx"`) — repository menerima `*sql.DB` standar, pool dikelola `database/sql`.

## Status

| Aspek                      | Nilai                                                                                                      |
| -------------------------- | ---------------------------------------------------------------------------------------------------------- |
| Wajib?                     | **Opsional** — kosongkan `POSTGRES_HOST` untuk skip                                                        |
| Bila `POSTGRES_HOST` diisi | **Wajib berhasil**: `POSTGRES_MAX_OPEN_CONNS > 0` dan ping OK, kalau tidak server **tidak start** (exit 1) |
| Consumer saat ini          | Belum ada                                                                                                  |
| Nilai saat di-skip         | `nil`                                                                                                      |

Beda dengan Redis (cache, boleh hilang): Postgres adalah sumber data — lebih baik gagal di startup daripada jalan setengah dan error di setiap request.

## Env

| Variabel                      | Wajib    | Default                    | Keterangan                                                                              |
| ----------------------------- | -------- | -------------------------- | --------------------------------------------------------------------------------------- |
| `POSTGRES_HOST`               | —        | —                          | Kosong = skip Postgres                                                                  |
| `POSTGRES_PORT`               |          | `5432`                     |                                                                                         |
| `POSTGRES_USER`               | ya\*     | —                          |                                                                                         |
| `POSTGRES_PASS`               | ya\*     | —                          | Karakter khusus aman — di-escape di `DSN()`                                             |
| `POSTGRES_DB`                 | ya\*     | —                          |                                                                                         |
| `POSTGRES_SSLMODE`            |          | `disable`                  | `disable` · `require` · `verify-full` (pakai `require`+ di luar lokal)                  |
| `POSTGRES_MAX_OPEN_CONNS`     | **ya\*** | —                          | **Batas koneksi pool per instance. Harus > 0.** Rekomendasi `10` — lihat [Rekomendasi](#rekomendasi-setting-max) |
| `POSTGRES_MAX_IDLE_CONNS`     |          | `0` → pakai default Go (2) | Rekomendasi **= max open** (`10`); otomatis di-clamp ≤ max open                          |
| `POSTGRES_CONN_MAX_LIFETIME`  |          | `0` = tanpa batas          | Rekomendasi `30m` — rotasi koneksi (failover, PgBouncer, LB)                            |
| `POSTGRES_CONN_MAX_IDLE_TIME` |          | `0` = tanpa batas          | Rekomendasi `5m` — lepas koneksi idle saat sepi                                         |

\* wajib bila `POSTGRES_HOST` diisi. Format durasi: Go duration (`30s`, `5m`, `1h`).

Untuk docker-compose ada `POSTGRES_SERVER_MAX_CONNECTIONS` (default `100`) → flag `max_connections` server Postgres lokal.

## Rekomendasi setting MAX

Default yang **efisien dan cukup** untuk service HTTP biasa (query < 50 ms, 1–4 instance):

```env
POSTGRES_MAX_OPEN_CONNS=10
POSTGRES_MAX_IDLE_CONNS=10
POSTGRES_CONN_MAX_LIFETIME=30m
POSTGRES_CONN_MAX_IDLE_TIME=5m
```

| Setting | Nilai | Kenapa |
|---|---|---|
| `MAX_OPEN_CONNS` | `10` | Query 20 ms → 1 koneksi ≈ 50 query/detik → 10 koneksi ≈ **500 query/detik per instance**, sudah lebih dari cukup untuk kebanyakan service. Pool kecil = Postgres tidak kebanjiran proses (tiap koneksi ±5–10 MB RAM di server). |
| `MAX_IDLE_CONNS` | **= max open** | Kalau idle < open, saat traffic naik-turun koneksi terus ditutup-buka (handshake + auth ±ms per koneksi, plus `TIME_WAIT`). Disamakan supaya pool stabil; pemborosan saat sepi diatasi `CONN_MAX_IDLE_TIME`. |
| `CONN_MAX_IDLE_TIME` | `5m` | Koneksi yang menganggur 5 menit ditutup → saat sepi (malam/weekend) pool menyusut sendiri, slot `max_connections` server kembali bebas. |
| `CONN_MAX_LIFETIME` | `30m` | Rotasi berkala: koneksi berpindah ke node baru setelah failover/DNS berubah, memory per-backend Postgres tidak menumpuk, dan masih di bawah timeout idle firewall/LB/PgBouncer yang umum (≥ 1 jam). |

### Per environment

| Environment | `MAX_OPEN` | `MAX_IDLE` | `LIFETIME` | `IDLE_TIME` | Catatan |
|---|---|---|---|---|---|
| development (lokal) | `5` | `5` | `30m` | `5m` | Hemat koneksi, banyak service lokal berbagi 1 Postgres |
| staging | `10` | `10` | `30m` | `5m` | Samakan dengan production supaya perilaku pool mirip |
| production | `10` (naik ke `20` bila perlu) | = max open | `30m` | `5m` | Hitung budget di bawah sebelum menaikkan |

### Hitung budget sebelum menaikkan

Batas keras ada di **server** (`max_connections`, default 100; 3 dicadangkan superuser). Semua instance — termasuk instance ekstra saat rolling deploy / autoscale — berbagi batas itu:

\[ \text{POSTGRES\_MAX\_OPEN\_CONNS} \le \left\lfloor \frac{\text{max\_connections} - \text{cadangan (superuser, migrasi, admin, service lain} \approx 15)}{\text{instance maksimum (termasuk surge deploy)}} \right\rfloor \]

| Skenario | Hitungan | Maks per instance |
|---|---|---|
| server 100, 2 instance (+1 saat deploy) | (100 − 15) / 3 | **28** → pakai 10–20 |
| server 100, 4 instance (+2 surge) | (100 − 15) / 6 | **14** → pakai 10 |
| server 100, 10 instance | (100 − 15) / 10 | **8** → pakai PgBouncer, bukan menaikkan `max_connections` |

Plafon kedua: koneksi yang **aktif bersamaan** di seluruh cluster idealnya ≈ `jumlah core CPU server × 2–4`. Melebihi itu tidak menambah throughput — query malah antre di CPU/lock Postgres. Jadi Postgres 4 core ≈ 8–16 koneksi aktif total sudah optimal.

### Kapan menyetel ulang

| Sinyal (`db.Stats()`) | Artinya | Tindakan |
|---|---|---|
| `WaitCount` / `WaitDuration` terus naik, CPU DB santai | Pool kekecilan | Naikkan `MAX_OPEN` bertahap (+5), cek budget |
| `WaitCount` naik **dan** CPU DB tinggi | DB yang jadi bottleneck | **Jangan** naikkan pool — optimasi query/index |
| `MaxIdleClosed` tinggi | Idle < kebutuhan normal | Pastikan `MAX_IDLE = MAX_OPEN` |
| `InUse` hampir selalu 0–2 | Pool kebesaran | Turunkan `MAX_OPEN` |
| Error `too many clients already` | Budget server terlampaui | Turunkan `MAX_OPEN` / pasang PgBouncer |

Cek dari sisi server:

```sql
SHOW max_connections;
SELECT count(*) FROM pg_stat_activity WHERE datname = current_database();
```

## Alur startup

```mermaid
flowchart TD
  A[config.NewConfig] --> B{POSTGRES_HOST terisi?}
  B -->|tidak| N[Postgres = nil, lanjut start]
  B -->|ya| C{MAX_OPEN_CONNS > 0?}
  C -->|tidak| X[startup failed, exit 1]
  C -->|ya| D[sql.Open pgx + set pool] --> E{Ping 5s OK?}
  E -->|tidak| X
  E -->|ya| OK[Postgres = *sql.DB]
```

Shutdown: cleanup dari `InitializeAppContext` memanggil `db.Close()` setelah Echo berhenti (`cmd/server.go`).

## Migrasi (goose)

Skema dikelola file SQL di `migrations/` memakai [goose](https://github.com/pressly/goose) (library, tanpa install CLI). Koneksi & pool sama dengan server (`.env`, `--env`).

```powershell
go run main.go migrate create add_foo sql   # buat migrations/<timestamp>_add_foo.sql
go run main.go migrate up                   # jalankan semua yang belum
go run main.go migrate status
go run main.go migrate down                 # rollback 1 langkah
```

Isi file:

```sql
-- +goose Up
CREATE TABLE foo (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE foo;
```

Aturan:

- Server **tidak** auto-migrate saat start — jalankan `migrate up` sebagai langkah deploy terpisah (Docker: `docker compose run --rm app migrate up`; image sudah membawa folder `migrations/`).
- File yang sudah ter-deploy **jangan diubah** — buat file baru.
- Selalu isi `-- +goose Down` (atau tulis alasan bila memang tidak bisa di-rollback).
- Versi tercatat di tabel `goose_db_version`.
- `POSTGRES_HOST` kosong → `migrate failed: POSTGRES_HOST is empty`.

## Health check

| Nama check | `required` | Cara ping | Bila down |
|---|---|---|---|
| `postgres` | `true` | `db.PingContext` (timeout 1 detik) | `/health` → `unhealthy` · 503 |

Detail: [`../features/health/readme.md`](../features/health/readme.md).

## Cara pakai di modul

1. Teruskan `deps.Postgres` dari `internal/route/route.go` ke constructor repository modul.
2. Bila modul **butuh** Postgres dan `deps.Postgres == nil` → jangan register route-nya (atau return `503` `db.unavailable`, lihat [`../commons/schema/http-code-rules.md`](../commons/schema/http-code-rules.md)).
3. SQL hanya di `infrastructure/persistence/`; selalu pakai `QueryContext`/`ExecContext` dengan `ctx` request supaya ikut `APP_CONTEXT_TIMEOUT`.
4. Placeholder Postgres: `$1, $2, ...` (bukan `?`).
5. Selalu `defer rows.Close()` — rows yang tidak ditutup menahan koneksi dan cepat menghabiskan pool.

```go
// internal/modules/foo/infrastructure/persistence/repository.go
type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindByID(ctx context.Context, id string) (*model.FooRow, error) {
	var row model.FooRow
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, created_at FROM foo WHERE id = $1`, id,
	).Scan(&row.ID, &row.Name, &row.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrFooNotFound
	}
	return &row, err
}
```

## Docker Compose

`docker compose up -d postgres` → Postgres 17 di `${POSTGRES_PORT}`, user/password/db dari `.env`, data di volume `postgres_data`. Service `app` di compose otomatis pakai host `postgres`.

## Troubleshooting

| Gejala                                                          | Tindakan                                                                                                                                    |
| --------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `startup failed: postgres: POSTGRES_MAX_OPEN_CONNS must be > 0` | Isi `POSTGRES_MAX_OPEN_CONNS`                                                                                                               |
| `startup failed: postgres: ping ... connection refused`         | Server mati / host-port salah. Mau jalan tanpa DB → kosongkan `POSTGRES_HOST`                                                               |
| `password authentication failed`                                | Cek `POSTGRES_USER` / `POSTGRES_PASS`                                                                                                       |
| `SSL is not enabled on the server`                              | `POSTGRES_SSLMODE=disable` (lokal)                                                                                                          |
| `FATAL: sorry, too many clients already`                        | Total koneksi > `max_connections` server — turunkan `POSTGRES_MAX_OPEN_CONNS` atau tambah PgBouncer, lihat [Hitung budget](#hitung-budget-sebelum-menaikkan) |
| Request lambat, DB santai                                       | Pool habis — cek rows yang tidak di-`Close()`, transaksi tidak di-commit/rollback                                                           |
