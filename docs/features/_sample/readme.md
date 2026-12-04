# [Sample] Get Foo Detail

> **Template.** Salin folder ini ke `docs/features/<domain>/<feature>/`, ganti semua isi bertanda `Foo`/`sample`, hapus file/folder yang tidak relevan, lalu hapus blok kutipan ini.
>
> ```
> <feature>/
> ├── readme.md                 # wajib — index: ringkasan, flow, lokasi kode, dependensi
> ├── prd/                      # kenapa & apa: latar belakang, scope, user story, acceptance criteria
> │   └── readme.md
> ├── plans/                    # bagaimana: rencana implementasi per iterasi
> │   ├── readme.md             #   index plan
> │   └── NN_<judul>.md
> ├── api/                      # wajib untuk endpoint HTTP
> │   ├── contract.md           #   request, response, error reason
> │   └── examples/             #   payload nyata (request.json, response.json, error_*.json)
> ├── domain/                   # aturan & makna bisnis
> │   ├── rules.md              #   aturan bisnis (wajib bila ada logika)
> │   ├── dictionary.md         #   kamus field & istilah (bila ada field baru)
> │   └── algorithm.md          #   perhitungan khusus fitur ini (bila ada)
> └── sql/                      # bila ada query penting
>     ├── 01_<langkah>.sql      #   bernomor sesuai urutan eksekusi
>     └── indexing.sql          #   index yang dibutuhkan
> ```

## Ringkasan

| Item           | Nilai                                   |
| -------------- | --------------------------------------- |
| Endpoint       | `GET /api/v1/sample/foo/:id`            |
| Domain / modul | `sample` / `foo`                        |
| Jenis          | Query (read-only)                       |
| Auth           | _(sebutkan middleware/guard, atau "—")_ |
| Owner          | _(nama / tim)_                          |
| Status         | draft · in-progress · released          |

**Tujuan:** satu-dua kalimat — masalah bisnis apa yang diselesaikan endpoint ini dan siapa pemakainya.

## Flow

```mermaid
sequenceDiagram
  participant C as Client
  participant H as interface/http
  participant Q as application/query
  participant R as persistence
  C->>H: GET /api/v1/sample/foo/:id
  H->>H: bind + validate DTO
  H->>Q: GetFooHandler.Handle(ctx, id)
  Q->>R: FindByID(ctx, id) — sql/01_get_foo.sql
  Q->>R: ListItems(ctx, id) — sql/02_list_items.sql
  R-->>Q: model.FooRow, []model.FooItemRow
  Q->>Q: hitung total_amount — domain/algorithm.md
  Q-->>H: domain.Foo
  H-->>C: api.OK(dto.FooResponse)
```

## Isi folder

| Topik                | Dokumen                                          |
| -------------------- | ------------------------------------------------ |
| Requirement          | [`prd/readme.md`](./prd/readme.md)               |
| Rencana implementasi | [`plans/`](./plans/readme.md)                    |
| Kontrak HTTP         | [`api/contract.md`](./api/contract.md)           |
| Contoh payload       | [`api/examples/`](./api/examples/)               |
| Aturan bisnis        | [`domain/rules.md`](./domain/rules.md)           |
| Kamus field          | [`domain/dictionary.md`](./domain/dictionary.md) |
| Perhitungan          | [`domain/algorithm.md`](./domain/algorithm.md)   |
| Query                | [`sql/`](./sql/)                                 |

Sinkron dengan `api/contract/contract_api.json` dan Postman collection di root project.

## Lokasi kode

| Layer       | Path                                                                   |
| ----------- | ---------------------------------------------------------------------- |
| Domain      | `internal/modules/sample/foo/domain/`                                  |
| Application | `internal/modules/sample/foo/application/query/get_foo.go`             |
| Persistence | `internal/modules/sample/foo/infrastructure/persistence/repository.go` |
| HTTP        | `internal/modules/sample/foo/interface/http/handler.go` · `dto/`       |
| Route       | `internal/route/route.go`                                              |

## Dependensi

| Jenis             | Nama                       | Docs                            |
| ----------------- | -------------------------- | ------------------------------- |
| Infra             | _(MySQL / Redis / ...)_    | `docs/infra/<komponen>.md`      |
| Integrasi         | _(service lain, bila ada)_ | `docs/integration/<service>.md` |
| Algoritma bersama | _(bila ada)_               | `docs/algorithm/<nama>.md`      |

## Changelog

| Tanggal    | Perubahan  | Oleh     |
| ---------- | ---------- | -------- |
| 2026-12-02 | Draft awal | _(nama)_ |
