# Features

Satu folder = 1 endpoint atau 1 modul. Struktur mirror kode: `internal/modules/<domain>/<feature>/` ↔ `docs/features/<domain>/<feature>/`. Aturan isi folder: lihat [`../readme.md`](../readme.md#4-features).

**Mulai fitur baru:** salin [`_sample/`](./_sample/readme.md) ke `<domain>/<feature>/`, lalu isi.

## Daftar

| Method | Path | Auth | Docs |
|---|---|---|---|
| GET | `/health` | — | [`health/readme.md`](./health/readme.md) — proses + Postgres + Redis |
