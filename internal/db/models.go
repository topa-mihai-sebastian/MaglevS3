package db

import (
	"time"

	"github.com/lib/pq"
)

type File struct {
	ID              int64 `gorm:"primaryKey"`
	OwnerID         int64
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

type User struct {
	ID         int64 `gorm:"primaryKey"`
	KeycloakID string
	Username   string
	Role       string
	CreatedAt  time.Time
}

func (ShardMap) TableName() string {
	return "shard_map"
}
