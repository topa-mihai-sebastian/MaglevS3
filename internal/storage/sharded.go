package storage

import "fmt"

type ShardedStorage struct {
	shards [256]*ReplicatedStorage
}

func NewShardedStorage(shardMap [][]string, urls map[string]string) (*ShardedStorage, error) {
	s := &ShardedStorage{}
	nodes := map[string]Storage{}

	for id, names := range shardMap {
		if len(names) == 0 {
			return nil, fmt.Errorf("shard %d has no nodes", id)
		}
		var replicas []Storage

		for _, name := range names {
			if nodes[name] == nil {
				url, ok := urls[name]
				if !ok {
					return nil, fmt.Errorf("unknown node %s", name)
				}
				nodes[name] = NewRemoteStorage(url)
			}
			replicas = append(replicas, nodes[name])
		}
		s.shards[id] = NewReplicatedStorage(replicas)
	}
	return s, nil
}

func (s *ShardedStorage) Put(hash [32]byte, data []byte) error {
	return s.shards[hash[0]].Put(hash, data)
}

func (s *ShardedStorage) Get(hash [32]byte) ([]byte, error) {
	return s.shards[hash[0]].Get(hash)
}

func (s *ShardedStorage) Has(hash [32]byte) (bool, error) {
	return s.shards[hash[0]].Has(hash)
}
