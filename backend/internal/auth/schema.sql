CREATE TABLE IF NOT EXISTS users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL UNIQUE,
    name text NOT NULL,
    password_hash text NOT NULL,
    role text NOT NULL CHECK (role IN ('admin', 'employee', 'guest')),
    active boolean NOT NULL DEFAULT true
);

-- Apply the same bcrypt format check to new and existing databases.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT FROM pg_constraint
        WHERE conrelid = 'users'::regclass AND conname = 'users_password_hash_bcrypt'
    ) THEN
        ALTER TABLE users ADD CONSTRAINT users_password_hash_bcrypt
            CHECK (password_hash ~ '^[$]2[aby][$](0[4-9]|[12][0-9]|3[01])[$][./A-Za-z0-9]{53}$');
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS sessions (
    token_hash bytea PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS sessions_expiry ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS employee_requests (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_at timestamptz,
    decided_by bigint REFERENCES users(id),
    CHECK (
        (status = 'pending' AND decided_at IS NULL AND decided_by IS NULL) OR
        (status <> 'pending' AND decided_at IS NOT NULL AND decided_by IS NOT NULL)
    )
);

CREATE TABLE IF NOT EXISTS rooms (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    capacity integer NOT NULL CHECK (capacity > 0),
    employee_reserved_seats integer NOT NULL DEFAULT 0
        CHECK (employee_reserved_seats >= 0 AND employee_reserved_seats <= capacity),
    active boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS room_access_rules (
    room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('guest', 'employee')),
    PRIMARY KEY (room_id, role)
);

-- Update the original demo room in existing local databases while keeping its ID.
UPDATE rooms
SET name = 'Тихая зона', capacity = 6, employee_reserved_seats = 2
WHERE name = 'Зона сотрудников' AND capacity = 8 AND employee_reserved_seats = 8
    AND NOT EXISTS (SELECT 1 FROM rooms WHERE name = 'Тихая зона');

INSERT INTO rooms (name, capacity, employee_reserved_seats)
VALUES
    ('Общая рабочая зона', 20, 8),
    ('Тихая зона', 6, 2)
ON CONFLICT (name) DO NOTHING;

INSERT INTO room_access_rules (room_id, role)
SELECT id, 'guest' FROM rooms WHERE name IN ('Общая рабочая зона', 'Тихая зона')
ON CONFLICT DO NOTHING;

INSERT INTO room_access_rules (room_id, role)
SELECT id, 'employee' FROM rooms WHERE name IN ('Общая рабочая зона', 'Тихая зона')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS room_visits (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id bigint NOT NULL REFERENCES rooms(id),
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_at_entry text NOT NULL CHECK (role_at_entry IN ('admin', 'employee', 'guest')),
    entered_at timestamptz NOT NULL DEFAULT now(),
    exited_at timestamptz,
    CHECK (exited_at IS NULL OR exited_at >= entered_at)
);

CREATE INDEX IF NOT EXISTS room_visits_active_by_room
    ON room_visits (room_id) WHERE exited_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS room_visits_one_active_per_user
    ON room_visits (user_id) WHERE exited_at IS NULL;

CREATE TABLE IF NOT EXISTS user_room_access (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, room_id)
);

CREATE TABLE IF NOT EXISTS access_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint REFERENCES users(id) ON DELETE SET NULL,
    room_id bigint REFERENCES rooms(id) ON DELETE SET NULL,

    event_type text NOT NULL
        CHECK (event_type IN ('entry', 'exit')),

    success boolean NOT NULL,

    reason text,

    created_at timestamptz NOT NULL DEFAULT now(),

    CHECK (
        (success = true AND reason IS NULL)
        OR
        (success = false AND reason IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS access_events_created_at
    ON access_events (created_at DESC);

CREATE INDEX IF NOT EXISTS access_events_user_id
    ON access_events (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS access_events_room_id
    ON access_events (room_id, created_at DESC);

CREATE TABLE IF NOT EXISTS qr_passes (
    id uuid PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    issued_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at = issued_at + interval '30 seconds'),
    used_at timestamptz CHECK (used_at >= issued_at AND used_at < expires_at),
    revoked_at timestamptz CHECK (revoked_at >= issued_at AND revoked_at < expires_at),
    CHECK (used_at IS NULL OR revoked_at IS NULL)
);

CREATE INDEX IF NOT EXISTS qr_passes_user_id ON qr_passes (user_id);
CREATE INDEX IF NOT EXISTS qr_passes_room_id ON qr_passes (room_id);
CREATE INDEX IF NOT EXISTS qr_passes_active_room_expiry
    ON qr_passes (room_id, expires_at) WHERE used_at IS NULL AND revoked_at IS NULL;


CREATE TABLE IF NOT EXISTS room_entry_windows (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, room_id, starts_at),
    CHECK (starts_at < ends_at)
);
