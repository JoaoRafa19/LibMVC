CREATE TABLE users (
    id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid(),
    name VARCHAR(20) UNIQUE NOT NULL,
    email TEXT UNIQUE NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    uptaded_at timestamptz NOT NULL DEFAULT now()
);

---- create above / drop below ----

DROP TABLE users;
