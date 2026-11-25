package db

import (
	"gorm.io/gorm"
	"gorm.io/driver/postgres"
)

func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func ListFiles(g *gorm.DB) ([]string, error) {
	var names []string

	err := g.Model(&File{}).Order("name").Pluck("name", &names).Error

	return names, err
}