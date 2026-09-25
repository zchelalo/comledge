-- name: CreateSection :exec
INSERT INTO sections (id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetSectionByID :one
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at
FROM sections
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetSectionBySlug :one
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at
FROM sections
WHERE slug = $1
  AND deleted_at IS NULL;

-- name: GetSectionByIDForUpdate :one
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at
FROM sections WHERE id = $1 AND deleted_at IS NULL FOR UPDATE;

-- name: ListSectionChildren :many
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at,
  EXISTS (
    SELECT 1
    FROM sections AS child
    WHERE child.parent_id = sections.id
      AND child.deleted_at IS NULL
  ) AS has_children
FROM sections
WHERE deleted_at IS NULL
  AND parent_id IS NOT DISTINCT FROM sqlc.narg(parent_id)::uuid
  AND (sqlc.narg(cursor_sort_order)::int IS NULL OR sort_order > sqlc.narg(cursor_sort_order)::int
    OR (sort_order = sqlc.narg(cursor_sort_order)::int AND id < sqlc.narg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL OR name ILIKE '%' || sqlc.narg(search)::text || '%' OR slug ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY sort_order, id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListSectionChildrenPrevious :many
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at,
  EXISTS (
    SELECT 1
    FROM sections AS child
    WHERE child.parent_id = sections.id
      AND child.deleted_at IS NULL
  ) AS has_children
FROM sections
WHERE deleted_at IS NULL
  AND parent_id IS NOT DISTINCT FROM sqlc.narg(parent_id)::uuid
  AND (sort_order < sqlc.arg(cursor_sort_order)::int
    OR (sort_order = sqlc.arg(cursor_sort_order)::int AND id > sqlc.arg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL OR name ILIKE '%' || sqlc.narg(search)::text || '%' OR slug ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY sort_order DESC, id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListSections :many
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at
FROM sections
WHERE deleted_at IS NULL
  AND (sqlc.narg(cursor_sort_order)::int IS NULL OR sort_order > sqlc.narg(cursor_sort_order)::int
    OR (sort_order = sqlc.narg(cursor_sort_order)::int AND id < sqlc.narg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL OR name ILIKE '%' || sqlc.narg(search)::text || '%' OR slug ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY sort_order, id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListSectionsPrevious :many
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at
FROM sections
WHERE deleted_at IS NULL
  AND (sort_order < sqlc.arg(cursor_sort_order)::int
    OR (sort_order = sqlc.arg(cursor_sort_order)::int AND id > sqlc.arg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL OR name ILIKE '%' || sqlc.narg(search)::text || '%' OR slug ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY sort_order DESC, id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: UpdateSection :execrows
UPDATE sections
SET parent_id = $2,
    name = $3,
    slug = $4,
    description = $5,
    sort_order = $6,
    updated_at = $7,
    deleted_at = $8
WHERE id = $1;
-- name: GetSectionPath :many
WITH RECURSIVE path AS (
  SELECT sections.id, sections.parent_id, sections.name, sections.slug, sections.description,
         sections.sort_order, sections.created_by, sections.created_at, sections.updated_at,
         sections.deleted_at, 0 AS depth, ARRAY[sections.id] AS visited
  FROM sections
  WHERE sections.id = $1 AND sections.deleted_at IS NULL
  UNION ALL
  SELECT parent.id, parent.parent_id, parent.name, parent.slug, parent.description, parent.sort_order,
         parent.created_by, parent.created_at, parent.updated_at, parent.deleted_at, path.depth + 1,
         path.visited || parent.id
  FROM sections parent
  JOIN path ON parent.id = path.parent_id
  WHERE parent.deleted_at IS NULL AND path.depth < 31 AND NOT parent.id = ANY(path.visited)
)
SELECT id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at, deleted_at
FROM path
ORDER BY depth DESC;
