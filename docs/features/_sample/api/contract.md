# API Contract — [Sample] Get Foo Detail

## Request

`GET /api/v1/sample/foo/:id`

### Headers

| Header         | Wajib | Keterangan                                  |
| -------------- | ----- | ------------------------------------------- |
| `X-Request-ID` | tidak | Dipakai di log; dibuat otomatis bila kosong |

### Path / query params

| Nama            | Lokasi | Tipe   | Wajib | Validasi   | Keterangan      |
| --------------- | ------ | ------ | ----- | ---------- | --------------- |
| `id`            | path   | string | ya    | `required` | ID Foo          |
| `include_items` | query  | bool   | tidak | —          | Default `false` |

Untuk `POST`/`PUT`, tambahkan tabel **Body** dengan kolom yang sama. Contoh: [`examples/request.json`](./examples/request.json).

## Response 200

```json
{
  "success": true,
  "data": {
    "id": "foo-001",
    "name": "Foo Pertama",
    "total_amount": 150000.5,
    "status": "active",
    "created_at": "2026-12-01T08:00:00.000+07:00"
  },
  "timestamp": "2026-12-02T12:00:00.000+07:00"
}
```

Contoh lengkap: [`examples/response.json`](./examples/response.json). Arti setiap field: [`../domain/dictionary.md`](../domain/dictionary.md).

## Error

| HTTP | `reason`                  | Kapan                                                                                                                |
| ---- | ------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| 400  | `request.invalid_payload` | Param tidak valid; detail di `errors[]`                                                                              |
| 404  | `foo.not_found`           | ID tidak ada atau berstatus `deleted` (rule R1) — [`examples/error_not_found.json`](./examples/error_not_found.json) |
| 429  | `http.rate_limited`       | Melewati rate limit                                                                                                  |
| 500  | `internal.server_error`   | Error tak terduga                                                                                                    |

Format envelope error: `docs/commons/readme.md#response-envelope--internalutilapi`.
