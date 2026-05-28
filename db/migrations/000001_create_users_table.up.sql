CREATE TYPE user_status AS ENUM (
    'active',
    'suspended',
    'deleted'
    );

CREATE TABLE users (
    id            uuid         PRIMARY KEY DEFAULT (uuidv7()),
    username      varchar(15)  UNIQUE NOT NULL,
    email         varchar(255) UNIQUE NOT NULL,
    first_name    varchar(64)  NOT NULL,
    last_name     varchar(64)  NOT NULL,
    date_of_birth date         NOT NULL,
    password_hash varchar(255) NOT NULL,
    status        user_status  NOT NULL DEFAULT 'active',
    created_at    timestamp    NOT NULL DEFAULT now(),
    updated_at    timestamp    NOT NULL DEFAULT now()
);