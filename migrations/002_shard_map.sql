CREATE TABLE nodes (
    id BIGSERIAL PRIMARY KEY,
    name TEXT not null unique ,
    url text not null,
    status text not null default 'UP' check (status in ('UP', 'DOWN', 'DRAINING'))
);

CREATE table shard_map (
    shard_id SMALLINT PRIMARY KEY check ( shard_id between 0 and 255),
    nodes TEXT[] not null
);

INSERT INTO nodes (name, url) VALUES
    ('node-a', 'http://localhost:9001'),
    ('node-b', 'http://localhost:9002'),
    ('node-c', 'http://localhost:9003');