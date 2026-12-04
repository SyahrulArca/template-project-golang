# PRD — [Sample] Get Foo Detail

Product requirement: **kenapa** fitur ini dibuat dan **apa** yang harus dipenuhi. Tidak membahas implementasi — itu di [`../plans/`](../plans/readme.md).

| Item      | Nilai                          |
| --------- | ------------------------------ |
| Requester | _(nama / tim / stakeholder)_   |
| Tanggal   | 2026-12-02                     |
| Status    | draft · approved · superseded  |
| Tiket     | _(link Jira / Linear / issue)_ |

## Latar belakang

Masalah yang terjadi sekarang dan dampaknya. Contoh: tim finance harus membuka 3 layar untuk melihat total Foo, sehingga rekap harian memakan waktu ±1 jam.

## Tujuan

1. Client dapat mengambil detail satu Foo beserta `total_amount` dalam satu request.
2. _(tujuan terukur lain)_

## Bukan tujuan (out of scope)

- Edit / hapus Foo.
- Export Excel/PDF.

## User story

| ID  | Sebagai      | Saya ingin                        | Supaya                       |
| --- | ------------ | --------------------------------- | ---------------------------- |
| US1 | staf finance | melihat total Foo tanpa item void | angka rekap sesuai pembukuan |

## Acceptance criteria

| ID  | Kriteria                                                   | Rule terkait             |
| --- | ---------------------------------------------------------- | ------------------------ |
| AC1 | Foo terhapus mengembalikan `404 foo.not_found`             | [R1](../domain/rules.md) |
| AC2 | `total_amount` mengabaikan item void, dibulatkan 2 desimal | [R2](../domain/rules.md) |
| AC3 | Response < 300 ms p95 untuk Foo dengan ≤ 1.000 item        | —                        |

## Pertanyaan terbuka

| Pertanyaan                                       | Ditanyakan ke | Jawaban   |
| ------------------------------------------------ | ------------- | --------- |
| Apakah item void perlu ikut dikirim di response? | _(PO)_        | _(belum)_ |
