-- [Sample] Index yang dibutuhkan query di folder ini.
-- Cek dulu dengan SHOW INDEX sebelum dijalankan di environment mana pun.

CREATE INDEX idx_foo_item_foo_id ON foo_item (foo_id);       -- 02_list_items.sql
