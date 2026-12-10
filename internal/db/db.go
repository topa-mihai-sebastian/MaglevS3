package db

import (
	"database/sql"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var incRefcountOnConflict = clause.OnConflict{
	Columns: []clause.Column{{Name: "hash"}},
	DoUpdates: clause.Assignments(map[string]any{
		"refcount":     gorm.Expr("chunks.refcount + 1"),
		"last_used_at": gorm.Expr("now()"),
	}),
}

const decRefcountSQL = `UPDATE chunks SET refcount = refcount - 1 WHERE hash = ?`

func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func ListFiles(g *gorm.DB, ownerID int64) ([]string, error) {
	var names []string

	err := g.Model(&File{}).Where("owner_id = ?", ownerID).Order("name").Pluck("name", &names).Error

	return names, err
}

func SaveUpload(g *gorm.DB, ownerID int64, name string, hashes [][32]byte) error {
	deadline := time.Now().Add(15 * time.Minute)

	return g.Transaction(func(tx *gorm.DB) error {
		var f File
		res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("owner_id = ? AND name = ?", ownerID, name).
			Limit(1).
			Find(&f)
		if res.Error != nil {
			return res.Error
		}

		if res.RowsAffected == 0 {
			f = File{
				OwnerID:         ownerID,
				Name:            name,
				CurrentVersion:  1,
				Status:          "PENDING_PAYMENT",
				PaymentDeadline: &deadline,
			}
			if err := tx.Create(&f).Error; err != nil {
				return err
			}
		} else {
			if err := releaseVersion(tx, f.ID, f.CurrentVersion); err != nil {
				return err
			}
			f.CurrentVersion++
			f.Status = "PENDING_PAYMENT"
			f.PaymentDeadline = &deadline
			if err := tx.Save(&f).Error; err != nil {
				return err
			}
		}

		for _, h := range hashes {
			c := Chunk{Hash: h[:], Refcount: 1, Status: "ACTIVE", LastUsedAt: time.Now()}
			if err := tx.Clauses(incRefcountOnConflict).Create(&c).Error; err != nil {
				return err
			}
		}

		for i, h := range hashes {
			m := Manifest{FileID: f.ID, Version: f.CurrentVersion, Idx: i, ChunkHash: h[:]}
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func GetManifest(g *gorm.DB, ownerID int64, name string) ([][32]byte, bool, error) {
	var hashes [][32]byte
	var found bool

	err := g.Transaction(func(tx *gorm.DB) error {
		var f File
		res := tx.Where("owner_id = ? AND name = ?", ownerID, name).Limit(1).Find(&f)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		found = true

		var rows []Manifest
		err := tx.Where("file_id = ? AND version = ?", f.ID, f.CurrentVersion).
			Order("idx").
			Find(&rows).
			Error
		if err != nil {
			return err
		}

		for _, r := range rows {
			hashes = append(hashes, [32]byte(r.ChunkHash))
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})

	return hashes, found, err
}

func DeleteFile(g *gorm.DB, ownerID int64, name string) (bool, error) {
	var found bool

	err := g.Transaction(func(tx *gorm.DB) error {
		var f File
		res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("owner_id = ? AND name = ?", ownerID, name).
			Limit(1).
			Find(&f)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		found = true

		if err := releaseVersion(tx, f.ID, f.CurrentVersion); err != nil {
			return err
		}
		return tx.Delete(&f).Error
	})
	return found, err
}

func releaseVersion(tx *gorm.DB, fileID int64, version int) error {
	var old []Manifest
	if err := tx.Where("file_id = ? AND version = ?", fileID, version).Find(&old).Error; err != nil {
		return err
	}

	for _, m := range old {
		if err := tx.Exec(decRefcountSQL, m.ChunkHash).Error; err != nil {
			return err
		}
	}

	return tx.Where("file_id = ? AND version = ?", fileID, version).Delete(&Manifest{}).Error
}

func EnsureUser(g *gorm.DB, keycloakID, username string) (int64, error) {
	var u User
	err := g.Where(User{KeycloakID: keycloakID}).
		Attrs(User{Username: username, Role: "user"}).
		FirstOrCreate(&u).Error
	return u.ID, err
}
