-- ============================================================================
-- TaskFlow — idempotent seed script
-- ============================================================================
-- Run automatically by backend/entrypoint.sh after migrations apply.
-- Every INSERT uses ON CONFLICT DO NOTHING so the script is safe to re-run
-- on container restart. First run creates the seed data; subsequent runs
-- are no-ops.
--
-- Creates:
--   1 test user (email: test@example.com, password: password123)
--   1 project   (Website Redesign)
--   3 tasks     (different statuses and priorities, all assigned to test user)
-- ============================================================================

-- Test user. The password_hash is generated via pgcrypto's crypt() with a
-- bcrypt salt at cost 12. Go's golang.org/x/crypto/bcrypt library can verify
-- this hash because both use the same $2a$ bcrypt format.
INSERT INTO users (id, name, email, password_hash, created_at)
VALUES (
    '11111111-1111-1111-1111-111111111111'::uuid,
    'Test User',
    'test@example.com',
    crypt('password123', gen_salt('bf', 12)),
    NOW()
)
ON CONFLICT (email) DO NOTHING;

-- Seed project
INSERT INTO projects (id, name, description, owner_id, created_at)
VALUES (
    '22222222-2222-2222-2222-222222222222'::uuid,
    'Website Redesign',
    'Q2 refresh of the marketing site',
    '11111111-1111-1111-1111-111111111111'::uuid,
    NOW()
)
ON CONFLICT (id) DO NOTHING;

-- Three seed tasks in different statuses and priorities, all assigned to the
-- test user and created by them.
INSERT INTO tasks (
    id, title, description, status, priority,
    project_id, assignee_id, creator_id,
    due_date, created_at, updated_at
)
VALUES
    (
        '33333333-3333-3333-3333-333333333333'::uuid,
        'Design homepage mockups',
        'Produce three design directions for the hero section',
        'in_progress',
        'high',
        '22222222-2222-2222-2222-222222222222'::uuid,
        '11111111-1111-1111-1111-111111111111'::uuid,
        '11111111-1111-1111-1111-111111111111'::uuid,
        NULL,
        NOW(),
        NOW()
    ),
    (
        '44444444-4444-4444-4444-444444444444'::uuid,
        'Update about page copy',
        'Rewrite the company story in plain language',
        'todo',
        'medium',
        '22222222-2222-2222-2222-222222222222'::uuid,
        '11111111-1111-1111-1111-111111111111'::uuid,
        '11111111-1111-1111-1111-111111111111'::uuid,
        NULL,
        NOW(),
        NOW()
    ),
    (
        '55555555-5555-5555-5555-555555555555'::uuid,
        'Deploy to staging',
        'Set up CI/CD pipeline for the staging environment',
        'done',
        'low',
        '22222222-2222-2222-2222-222222222222'::uuid,
        '11111111-1111-1111-1111-111111111111'::uuid,
        '11111111-1111-1111-1111-111111111111'::uuid,
        NULL,
        NOW(),
        NOW()
    )
ON CONFLICT (id) DO NOTHING;
