-- [Sample] 02 — item untuk total_amount (domain/algorithm.md)
-- Kode: internal/modules/sample/foo/infrastructure/persistence/repository.go → ListItems
-- Param: ? = foo.id

SELECT fi.amount, fi.is_void
FROM foo_item fi
WHERE fi.foo_id = ?;
