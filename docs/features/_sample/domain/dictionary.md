# Dictionary — [Sample] Get Foo Detail

## Field response

| Field JSON     | Tipe   | Satuan / format   | Sumber (tabel.kolom)   | Keterangan                                             |
| -------------- | ------ | ----------------- | ---------------------- | ------------------------------------------------------ |
| `id`           | string | —                 | `foo.id`               | ID unik                                                |
| `name`         | string | —                 | `foo.name`             |                                                        |
| `total_amount` | number | Rupiah, 2 desimal | `SUM(foo_item.amount)` | Lihat [`algorithm.md`](./algorithm.md)                 |
| `status`       | string | enum              | `foo.status`           | `active` · `inactive` (`deleted` tidak pernah dikirim) |
| `created_at`   | string | ISO-8601 WIB      | `foo.created_at`       |                                                        |

## Istilah

| Istilah | Arti                |
| ------- | ------------------- |
| Foo     | _(definisi bisnis)_ |
