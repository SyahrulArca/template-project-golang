# Algorithm — [Sample] Get Foo Detail

Khusus fitur ini. Kalau rumus ini mulai dipakai fitur lain → pindahkan ke `docs/algorithm/` dan ganti file ini dengan link.

## `total_amount`

**Input:** daftar `foo_item` milik Foo (`amount` dalam Rupiah, `is_void` boolean) — dari [`../sql/02_list_items.sql`](../sql/02_list_items.sql).

**Langkah:**

1. Abaikan item dengan `is_void = true`.
2. Jumlahkan `amount` sisanya.
3. Bulatkan ke 2 desimal (half-up).

\[ total_amount = round*2\left(\sum*{i \,:\, \neg void_i} amount_i\right) \]

## Edge case

| Kondisi         | Hasil |
| --------------- | ----- |
| Tidak ada item  | `0`   |
| Semua item void | `0`   |

## Contoh

| item | amount    | is_void |
| ---- | --------- | ------- |
| 1    | 100000.25 | false   |
| 2    | 50000.25  | false   |
| 3    | 99999     | true    |

`total_amount = 150000.50`

**Kode:** `internal/modules/sample/foo/domain/total.go` · test `total_test.go`
