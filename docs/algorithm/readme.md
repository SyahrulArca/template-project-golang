# Algorithm

Narasi perhitungan / penarikan data yang **universal** di project ini (dipakai ≥ 2 fitur). Algoritma khusus satu endpoint tinggal di `features/<domain>/<feature>/domain/algorithm.md`.

Implementasi kode: `internal/shared/<package>/` — pure function, tanpa SQL/HTTP.

## Daftar

| Algoritma     | File | Kode | Dipakai oleh |
| ------------- | ---- | ---- | ------------ |
| _(belum ada)_ |      |      |              |

## Template

Salin untuk algoritma baru → `docs/algorithm/<nama>.md`:

```markdown
# <Nama Algoritma>

## Tujuan

Satu-dua kalimat: masalah apa yang diselesaikan.

## Input

| Nama | Tipe | Satuan | Keterangan |
| ---- | ---- | ------ | ---------- |

## Output

| Nama | Tipe | Satuan | Keterangan |
| ---- | ---- | ------ | ---------- |

## Langkah / Rumus

1. ...
   \[ hasil = ... \]

## Edge case

- Pembagi nol → ...
- Data kosong → ...

## Contoh perhitungan

Input: ... → Output: ...

## Kode & test

- `internal/shared/<package>/<file>.go`
- `internal/shared/<package>/<file>_test.go`
```
