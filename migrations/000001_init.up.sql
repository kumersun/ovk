CREATE TABLE users (
    id              BIGSERIAL PRIMARY KEY,
    email           TEXT        NOT NULL,
    password_hash   TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_unique UNIQUE (email)
);

CREATE TABLE guests (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    full_name    TEXT        NOT NULL,
    phone        TEXT        NOT NULL,
    room_number  TEXT        NOT NULL,
    check_in     DATE        NOT NULL,
    check_out    DATE        NOT NULL,
    note         TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT guests_dates_check CHECK (check_out >= check_in)
);

-- Все выборки guests scoped по владельцу; список отдаём от новых к старым.
CREATE INDEX guests_user_id_created_at_idx ON guests (user_id, created_at DESC);
