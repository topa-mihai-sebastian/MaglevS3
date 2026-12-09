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
    ('node-a', 'http://storage-a:9000'),
    ('node-b', 'http://storage-b:9000'),
    ('node-c', 'http://storage-c:9000'),
    ('node-d', 'http://storage-d:9000'),
    ('node-e', 'http://storage-e:9000');
