# 01 — Implementasi awal

| Item     | Nilai                                                 |
| -------- | ----------------------------------------------------- |
| PRD      | [`../prd/readme.md`](../prd/readme.md) — US1, AC1–AC3 |
| Status   | draft                                                 |
| Estimasi | _(mis. 2 hari)_                                       |

## Pendekatan

Ringkas solusi yang dipilih dan alasannya. Contoh: query detail + list item terpisah lalu jumlahkan di domain (bukan `SUM` di SQL), supaya aturan void & pembulatan bisa di-unit-test tanpa DB.

Alternatif yang ditolak:

| Alternatif   | Alasan ditolak                                 |
| ------------ | ---------------------------------------------- |
| `SUM` di SQL | Aturan pembulatan tersebar di SQL, sulit dites |

## Langkah

- [ ] Domain: `Foo`, `TotalAmount()` + test ([`../domain/algorithm.md`](../domain/algorithm.md))
- [ ] Persistence: `FindByID`, `ListItems` ([`../sql/`](../sql/))
- [ ] Application: `GetFooHandler` + interface `FooReader` inline
- [ ] HTTP: DTO + handler, register di `internal/route/route.go`
- [ ] Index: jalankan [`../sql/indexing.sql`](../sql/indexing.sql) di staging
- [ ] Sinkron `api/contract/contract_api.json` + Postman + [`../api/contract.md`](../api/contract.md)

## Risiko

| Risiko                                 | Mitigasi                                           |
| -------------------------------------- | -------------------------------------------------- |
| Foo dengan item sangat banyak → lambat | Index `foo_item(foo_id)`; ukur p95 sebelum release |

## Verifikasi

- Unit test domain hijau (`make test`).
- Postman `GET /api/v1/sample/foo/:id` lulus untuk AC1–AC3.
