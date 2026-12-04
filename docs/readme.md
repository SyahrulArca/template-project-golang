# Dokumentasi Project

Panduan cara menyusun dokumentasi. Setiap folder punya satu tanggung jawab, jadi sebelum menulis, tentukan dulu **pertanyaan apa yang dijawab dokumen ini**, lalu taruh di folder yang menjawab pertanyaan itu.

## Struktur

```
docs/
├── readme.md          # file ini — definisi & aturan penyusunan docs
├── algorithm/         # "bagaimana cara menghitung X?"           (universal)
├── architecture/      # "kenapa & bagaimana project ini disusun?"
├── commons/           # "helper/service umum apa yang bisa dipakai?"
├── features/          # "endpoint/modul X melakukan apa?"
├── infra/             # "bagaimana project terhubung ke MySQL/Redis/...?"
└── integration/       # "bagaimana project bicara dengan service lain?"
```

## Definisi folder

### 1. `algorithm/`

Narasi perhitungan atau penarikan data yang **common / universal** di project ini.

- **Masuk sini** kalau rumus/alur dipakai (atau akan dipakai) oleh **≥ 2 fitur**, atau merupakan aturan bisnis baku yang tidak terikat satu endpoint. Contoh: rumus FCR, kalkulasi saldo berjalan, aturan pembulatan, konversi zona waktu.
- **Bukan di sini** kalau hanya berlaku untuk satu endpoint — taruh di `features/<domain>/<feature>/domain/algorithm.md`.
- Isi minimal: tujuan, input, output, rumus/langkah, edge case, contoh angka, lokasi kode (`internal/shared/...`).
- Kalau sebuah algoritma fitur ternyata dipakai fitur lain → **pindahkan ke sini** dan ganti versi lama dengan link.

### 2. `architecture/`

Prinsip dan referensi bagaimana project ini dikembangkan. Base: **DDD, SOLID, KISS**.

- Isi: prinsip, struktur folder & layer, aturan import antar modul, pola CQRS, konvensi penamaan, keputusan arsitektur (ADR).
- Keputusan baru yang mengubah cara kerja project → tambah file di sini (mis. `adr-001-<judul>.md`), jangan diselipkan di docs fitur.

### 3. `commons/`

Dokumentasi **service dan utils yang umum dipakai** lintas modul — kode di `internal/util/`, `internal/shared/`, `internal/middleware/`, `infras/`.

- Isi per helper: fungsi apa, kapan dipakai, contoh pemakaian, batasan.
- Bedanya dengan `algorithm/`: `commons/` = **alat** (response envelope, logger, validator); `algorithm/` = **rumus/narasi bisnis**.

### 4. `features/`

Satu folder = **1 endpoint atau 1 modul**. Folder ini akan terus bertambah seiring endpoint baru.

```
features/<domain>/<feature>/
├── readme.md              # wajib — index: ringkasan, flow, lokasi kode, dependensi
├── prd/readme.md          # kenapa & apa: scope, user story, acceptance criteria
├── plans/                 # bagaimana: NN_<judul>.md per iterasi + readme.md index
├── api/                   # wajib untuk endpoint HTTP
│   ├── contract.md        #   request / response / error reason
│   └── examples/          #   request.json, response.json, error_*.json
├── domain/
│   ├── rules.md           #   aturan bisnis (ID R1, R2, ...)
│   ├── dictionary.md      #   bila ada field/istilah baru
│   └── algorithm.md       #   bila ada perhitungan khusus fitur ini saja
└── sql/                   # bila ada query penting
    ├── 01_<langkah>.sql   #   bernomor sesuai urutan eksekusi
    └── indexing.sql
```

Subfolder yang tidak relevan **tidak perlu dibuat** (mis. fitur tanpa SQL → tanpa `sql/`).

- Template siap salin: [`features/_sample/`](./features/_sample/readme.md).
- Struktur folder mirror kode: `internal/modules/<domain>/<feature>/` ↔ `docs/features/<domain>/<feature>/`.
- Setiap tambah/ubah/hapus endpoint → update **bersamaan**: docs fitur + `api/contract/contract_api.json` + `api/postman/*.postman_collection.json`.

### 5. `infra/`

Koneksi **langsung ke teknologi** lewat driver/protokolnya, dan isi datanya kita yang tentukan: database (Postgres, MySQL, MongoDB), cache (Redis), broker (Kafka, RabbitMQ), object storage (S3, MinIO), SMTP, WebSocket yang kita sajikan, dll. Managed cloud (RDS, ElastiCache) tetap infra.

- Satu file per komponen: `infra/<komponen>.md`. Kode client: `infras/<teknologi>.go`.
- Isi: env var yang dibutuhkan, alur inisialisasi saat startup, pool/timeout, wajib atau opsional, health check, troubleshooting.
- **Wajib:** komponen baru didaftarkan di `GET /health` — aturan `.cursor/rules/health-check.mdc`.

### 6. `integration/`

Koneksi ke **aplikasi lain** lewat kontrak API bisnis milik mereka — service internal (SSO, service tim lain) maupun pihak ketiga (payment gateway, WhatsApp API, OpenAI, email API vendor, webhook masuk).

- Satu file per service tujuan: `integration/<nama-service>.md`. Kode client: `internal/platform/<service>/client.go`.
- Isi: tujuan integrasi, base URL & env, auth, endpoint yang dipanggil, mapping request/response, timeout/retry, error handling, health check, kontak/owner.
- **Wajib:** service baru didaftarkan di `GET /health` — aturan `.cursor/rules/health-check.mdc`.
### Infra atau integration?

Patokan singkat: **konek ke teknologi → `infra/`; konek ke aplikasi → `integration/`.** Tes ganti vendor: kalau pindah vendor cukup ganti DSN/endpoint → infra; kalau mapping request/response harus ditulis ulang → integration. Contoh lengkap, kasus ambigu, dan checklist implementasi: `.cursor/rules/infra-vs-integration.mdc`.

## Aturan umum

1. **Satu fakta, satu tempat.** Kalau perlu di dua tempat, tulis di satu dan link dari yang lain.
2. **Lokasi kode wajib disebut** (path file/package) supaya docs bisa ditelusuri ke implementasi.
3. **Docs ikut PR.** Perubahan kode yang mengubah perilaku → docs di-update di PR yang sama.
4. Nama file `kebab-case` / `snake_case` konsisten; entry point tiap folder `readme.md`.
5. Bahasa: Indonesia untuk narasi, istilah teknis tetap Inggris.

## Pohon keputusan singkat

| Pertanyaan | Folder |
|---|---|
| Rumus dipakai banyak fitur? | `algorithm/` |
| Rumus cuma untuk 1 endpoint? | `features/<domain>/<feature>/domain/algorithm.md` |
| Aturan/prinsip struktur kode? | `architecture/` |
| Helper/util yang dipakai di mana-mana? | `commons/` |
| Spesifikasi endpoint/modul? | `features/` |
| Konek ke teknologi lewat driver/protokol (DB, cache, queue, storage, socket)? | `infra/` |
| Konek ke aplikasi lain lewat API bisnisnya (internal / pihak ketiga)? | `integration/` |
