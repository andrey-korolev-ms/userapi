CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL
);
INSERT INTO users (email, name) VALUES ('ann@example.com', 'ann') ON CONFLICT (email) DO NOTHING;
