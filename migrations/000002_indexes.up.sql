CREATE UNIQUE INDEX IF NOT EXISTS slots_room_start_at_uidx
    ON slots (room_id, start_at);

CREATE INDEX IF NOT EXISTS slots_schedule_start_at_idx
    ON slots (schedule_id, start_at);

CREATE INDEX IF NOT EXISTS bookings_created_at_idx
    ON bookings (created_at DESC);

CREATE INDEX IF NOT EXISTS bookings_user_status_created_at_idx
    ON bookings (user_id, status, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS bookings_one_active_per_slot_idx
    ON bookings (slot_id)
    WHERE status = 'active';
