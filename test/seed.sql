BEGIN;

SET TIME ZONE 'UTC';

TRUNCATE bookings, slots, schedules, rooms, users CASCADE;

INSERT INTO users (id, email, password_hash, role, created_at) VALUES
    ('00000000-0000-0000-0000-000000000001', 'admin@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin', NOW()),
    ('00000000-0000-0000-0000-000000000002', 'user@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'user', NOW());

INSERT INTO rooms (id, name, description, capacity, created_at) VALUES
    ('10000000-0000-0000-0000-000000000001', 'Avito Focus', 'Small room for quick syncs and interviews.', 4, NOW()),
    ('10000000-0000-0000-0000-000000000002', 'Avito Board', 'Main meeting room for workshops and planning.', 10, NOW()),
    ('10000000-0000-0000-0000-000000000003', 'Avito Quiet', 'Room without schedule to test unavailable rooms.', 2, NOW());

INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at) VALUES
    ('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', ARRAY[1, 2, 3, 4, 5, 6, 7], '09:00:00', '11:00:00', NOW()),
    ('20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000002', ARRAY[1, 2, 3, 4, 5, 6, 7], '13:00:00', '15:00:00', NOW());

WITH base AS (
    SELECT date_trunc('day', NOW()) AS today, NOW() AS created_at
)
INSERT INTO slots (id, room_id, schedule_id, start_at, end_at, created_at)
SELECT
    '30000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000001',
    today + INTERVAL '1 day 9 hours',
    today + INTERVAL '1 day 9 hours 30 minutes',
    created_at
FROM base
UNION ALL
SELECT
    '30000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000001',
    today + INTERVAL '1 day 9 hours 30 minutes',
    today + INTERVAL '1 day 10 hours',
    created_at
FROM base
UNION ALL
SELECT
    '30000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000001',
    today + INTERVAL '1 day 10 hours',
    today + INTERVAL '1 day 10 hours 30 minutes',
    created_at
FROM base
UNION ALL
SELECT
    '30000000-0000-0000-0000-000000000004',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000002',
    today + INTERVAL '2 days 13 hours',
    today + INTERVAL '2 days 13 hours 30 minutes',
    created_at
FROM base
UNION ALL
SELECT
    '30000000-0000-0000-0000-000000000005',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000002',
    today + INTERVAL '2 days 13 hours 30 minutes',
    today + INTERVAL '2 days 14 hours',
    created_at
FROM base
UNION ALL
SELECT
    '30000000-0000-0000-0000-000000000006',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000002',
    today - INTERVAL '1 day' + INTERVAL '13 hours',
    today - INTERVAL '1 day' + INTERVAL '13 hours 30 minutes',
    created_at
FROM base
UNION ALL
SELECT
    '30000000-0000-0000-0000-000000000007',
    '10000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000001',
    today + INTERVAL '3 days 9 hours',
    today + INTERVAL '3 days 9 hours 30 minutes',
    created_at
FROM base;

WITH base AS (
    SELECT NOW() AS current_time
)
INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at, cancelled_at)
SELECT
    '40000000-0000-0000-0000-000000000001',
    '30000000-0000-0000-0000-000000000001',
    '00000000-0000-0000-0000-000000000002',
    'active',
    'https://meet.avito.test/booking-1',
    current_time - INTERVAL '2 hours',
    NULL
FROM base
UNION ALL
SELECT
    '40000000-0000-0000-0000-000000000002',
    '30000000-0000-0000-0000-000000000005',
    '00000000-0000-0000-0000-000000000002',
    'cancelled',
    NULL,
    current_time - INTERVAL '90 minutes',
    current_time - INTERVAL '30 minutes'
FROM base
UNION ALL
SELECT
    '40000000-0000-0000-0000-000000000003',
    '30000000-0000-0000-0000-000000000006',
    '00000000-0000-0000-0000-000000000002',
    'cancelled',
    NULL,
    current_time - INTERVAL '26 hours',
    current_time - INTERVAL '25 hours 30 minutes'
FROM base
UNION ALL
SELECT
    '40000000-0000-0000-0000-000000000004',
    '30000000-0000-0000-0000-000000000004',
    '00000000-0000-0000-0000-000000000002',
    'active',
    'https://meet.avito.test/booking-4',
    current_time - INTERVAL '45 minutes',
    NULL
FROM base;

COMMIT;
