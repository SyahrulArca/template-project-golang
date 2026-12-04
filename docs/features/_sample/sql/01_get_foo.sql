-- [Sample] 01 — detail Foo (rule R1: exclude deleted)
-- Kode: internal/modules/sample/foo/infrastructure/persistence/repository.go → FindByID
-- Param: ? = foo.id

SELECT f.id, f.name, f.status, f.created_at
FROM foo f
WHERE f.id = ?
  AND f.status <> 'deleted';
