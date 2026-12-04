package db

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func ListUpNodes(g *gorm.DB) ([]string, error) {
	var names []string
	err := g.Model(&Node{}).
		Order("name").
		Where("status = ?", "UP").
		Pluck("name", &names).Error
	return names, err
}

func SaveShardMap(g *gorm.DB, shards [][]string) error {
	return g.Transaction(
		func(tx *gorm.DB) error {
			for id, nodes := range shards {
				row := ShardMap{ShardID: int16(id), Nodes: nodes}
				err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "shard_id"}},
					DoUpdates: clause.AssignmentColumns([]string{"nodes"}),
				}).Create(&row).Error
				if err != nil {
					return err
				}
			}
			return nil
		})
}

func LoadShardMap(g *gorm.DB) ([][]string, error) {
	var rows []ShardMap

	err := g.Order("shard_id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	shards := make([][]string, 256)
	for _, r := range rows {
		shards[r.ShardID] = r.Nodes
	}
	return shards, nil
}

func NodeURLs(g *gorm.DB) (map[string]string, error) {
	var nodes []Node

	err := g.Find(&nodes).Error
	if err != nil {
		return nil, err
	}
	urls := make(map[string]string)
	for _, n := range nodes {
		urls[n.Name] = n.URL
	}
	return urls, nil
}
