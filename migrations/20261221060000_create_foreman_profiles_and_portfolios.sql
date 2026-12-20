-- +goose Up
CREATE TABLE IF NOT EXISTS foreman_profiles (
    user_id           bigint PRIMARY KEY REFERENCES users(id),
    headline          varchar(255) NOT NULL DEFAULT '',
    location_name     varchar(255) NOT NULL DEFAULT '',
    avatar_key        text NULL,
    years_experience  int NOT NULL DEFAULT 0,
    rating_avg        numeric(2,1) NOT NULL DEFAULT 0,
    rating_count      int NOT NULL DEFAULT 0,
    projects_done     int NOT NULL DEFAULT 0,
    on_time_rate      int NOT NULL DEFAULT 0,
    is_verified       boolean NOT NULL DEFAULT false,
    price_per_m2_min  bigint NOT NULL DEFAULT 0,
    price_per_m2_max  bigint NOT NULL DEFAULT 0,
    available_from    date NULL,
    created_at        timestamptz NOT NULL,
    updated_at        timestamptz NOT NULL,
    CHECK (price_per_m2_max >= price_per_m2_min)
);

CREATE TABLE IF NOT EXISTS foreman_portfolios (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id   uuid NOT NULL UNIQUE,
    foreman_id  bigint NOT NULL REFERENCES users(id),
    title       varchar(255) NOT NULL,
    area_m2     int NOT NULL,
    cost        bigint NOT NULL,
    photo_key   text NOT NULL,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_foreman_portfolios_01 ON foreman_portfolios(foreman_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_foreman_portfolios_01;
DROP TABLE IF EXISTS foreman_portfolios;
DROP TABLE IF EXISTS foreman_profiles;
