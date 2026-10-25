-- +goose Up
-- What a family member is, stored as data rather than known from ids
-- (spec/milestones/17-domain-packages.md, Q1). Before this, Go code knew the
-- Family bucket as id 100 and the children as ids 3 and 4. Other families are
-- planned, and each will have its own bucket and children, so fixed ids could
-- not work. The CHECK keeps the three values the only ones; internal/family
-- names them in Go.
ALTER TABLE family_member ADD COLUMN role TEXT NOT NULL DEFAULT 'parent'
    CHECK (role IN ('parent', 'child', 'bucket'));
UPDATE family_member SET role = 'child' WHERE id IN (3, 4);
UPDATE family_member SET role = 'bucket' WHERE id = 100;

-- +goose Down
ALTER TABLE family_member DROP COLUMN role;
