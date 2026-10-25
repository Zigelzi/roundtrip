-- Keep query files ASCII-only: a multi-byte character (even in a comment)
-- made sqlc slice the following queries at the wrong offsets.

-- name: ListFamilyMembers :many
SELECT id, name, role
FROM family_member
ORDER BY id;

-- name: ListPeople :many
-- The people, excluding the Family bucket. For anything that means "each
-- person": the "who is going" choices on a new trip (milestone 07) and the
-- names FAMILY_NAMES renames. The bucket is not a person, so it must never be
-- offered as one. 'bucket' is internal/family's Bucket.
SELECT id, name, role
FROM family_member
WHERE role != 'bucket'
ORDER BY id;

-- name: UpdateFamilyMemberName :execrows
UPDATE family_member
SET name = ?
WHERE id = ?;
