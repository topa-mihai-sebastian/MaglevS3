package db

import (
	"github.com/lib/pq"
	"time"
)

type File struct {
	ID              int64 `gorm:"primaryKey"`
	Name            string
	CurrentVersion  int
	Status          string
	PaymentDeadline *time.Time
	CreatedAt       time.Time
}

type Chunk struct {
	Hash       []byte `gorm:"primaryKey"`
	Refcount   int
	Status     string
	LastUsedAt time.Time
}

type Manifest struct {
	FileID    int64 `gorm:"primaryKey"`
	Version   int   `gorm:"primaryKey"`
	Idx       int   `gorm:"primaryKey"`
	ChunkHash []byte
}

type Node struct {
	ID     int64 `gorm:"primaryKey"`
	Name   string
	URL    string
	Status string
}

type ShardMap struct {
	ShardID int16          `gorm:"primaryKey;autoIncrement:false"`
	Nodes   pq.StringArray `gorm:"type:text[]"`
}

func (ShardMap) TableName() string {
	return "shard_map"
}
