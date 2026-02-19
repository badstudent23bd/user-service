CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    age INTEGER NOT NULL CHECK (age >= 0),
    role TEXT NOT NULL
);

INSERT INTO users (name, email, age, role)
VALUES ('default-user', 'default@example.com', 21, 'member')
ON CONFLICT (email) DO NOTHING;
