CREATE TABLE users (
    id          BIGSERIAL   PRIMARY KEY,
    keycloak_id UUID        NOT NULL UNIQUE,
    username    TEXT        NOT NULL,
    role        TEXT        NOT NULL DEFAULT 'user'
                CHECK (role IN ('user', 'admin')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE files ADD COLUMN owner_id BIGINT NOT NULL REFERENCES users (id);
ALTER TABLE files DROP CONSTRAINT files_name_key;
ALTER TABLE files ADD CONSTRAINT files_owner_name_key UNIQUE (owner_id, name);
