# Rules — [Sample] Get Foo Detail

Aturan bisnis yang harus dipenuhi implementasi. Tiap aturan diberi ID supaya bisa dirujuk dari test & PR.

| ID  | Aturan                                                      | Akibat bila dilanggar | Kode                                                       |
| --- | ----------------------------------------------------------- | --------------------- | ---------------------------------------------------------- |
| R1  | Foo dengan `status = deleted` dianggap tidak ada            | `404 foo.not_found`   | `domain/foo.go`                                            |
| R2  | `total_amount` tidak menghitung item void                   | —                     | `domain/total.go` — lihat [`algorithm.md`](./algorithm.md) |
| R3  | _(filter default, batas data, pembulatan, hak akses, dll.)_ |                       |                                                            |

Aturan yang berlaku lintas fitur → tulis di `docs/algorithm/` atau `docs/architecture/`, di sini cukup link.
