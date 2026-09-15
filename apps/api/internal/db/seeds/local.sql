BEGIN;

INSERT INTO users (id, email, password_hash)
VALUES (
  '00000000-0000-7000-8000-000000000001',
  'admin@example.com',
  '$2b$12$K6ernIUkehgeXxWnjclT3O4W8zStRpG2i66cpw4v6rv9zNrw.YSZy'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO user_permissions (user_id, permission_id, effect, granted_by)
VALUES (
  '00000000-0000-7000-8000-000000000001',
  '00000000-0000-7000-8000-000000000003',
  'allow',
  '00000000-0000-7000-8000-000000000001'
)
ON CONFLICT (user_id, permission_id) DO NOTHING;

INSERT INTO roles (id, key, name, description, deleted_at)
VALUES (
  '00000000-0000-7000-8000-000000000002',
  'editor',
  'Editor',
  'Edits and views knowledge',
  NULL
)
ON CONFLICT (id) DO UPDATE
SET key = EXCLUDED.key,
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    deleted_at = NULL;

INSERT INTO role_permissions (role_id, permission_id, effect)
VALUES
  ('00000000-0000-7000-8000-000000000002', '00000000-0000-7000-8000-000000000011', 'allow'),
  ('00000000-0000-7000-8000-000000000002', '00000000-0000-7000-8000-000000000012', 'allow')
ON CONFLICT (role_id, permission_id) DO NOTHING;

INSERT INTO article_types (
  id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication
)
VALUES (
  '00000000-0000-7000-8000-000000000005',
  'guide',
  'Guide',
  'General knowledge guide',
  true,
  true,
  true
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO article_levels (id, key, name, description, sort_order)
VALUES (
  '00000000-0000-7000-8000-000000000006',
  'internal',
  'Internal',
  'Internal knowledge',
  10
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO sections (id, name, slug, description, sort_order, created_by)
VALUES (
  '00000000-0000-7000-8000-000000000007',
  'Engineering',
  'engineering',
  'Engineering knowledge',
  10,
  '00000000-0000-7000-8000-000000000001'
)
ON CONFLICT (id) DO NOTHING;

COMMIT;
