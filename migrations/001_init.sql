CREATE TABLE files (
    id               BIGSERIAL PRIMARY KEY,
    name             TEXT        NOT NULL UNIQUE,
    current_version  INT         NOT NULL DEFAULT 1,
    status           TEXT        NOT NULL DEFAULT 'PENDING_PAYMENT'
                     CHECK (status IN ('PENDING_PAYMENT', 'ACTIVE', 'EVICTED')),
    payment_deadline TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE chunks (
    hash         BYTEA       PRIMARY KEY CHECK (length(hash) = 32),
    refcount     INT         NOT NULL DEFAULT 0 CHECK (refcount >= 0),
    status       TEXT        NOT NULL DEFAULT 'ACTIVE'
                 CHECK (status IN ('ACTIVE', 'DELETING')),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX chunks_gc_idx ON chunks (last_used_at) WHERE refcount = 0;

CREATE TABLE manifests (
    file_id    BIGINT NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    version    INT    NOT NULL,
    idx        INT    NOT NULL CHECK (idx >= 0),
    chunk_hash BYTEA  NOT NULL REFERENCES chunks (hash),
    PRIMARY KEY (file_id, version, idx)
);
