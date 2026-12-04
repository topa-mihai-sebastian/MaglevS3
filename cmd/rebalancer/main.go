package main

import (
	"log"
	"os"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/db"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/maglev"
)

func main() {
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost user=maglev password=maglev dbname=maglev port=5432 sslmode=disable"
	}
	conn, err := db.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}
	names, err := db.ListUpNodes(conn)
	if err != nil {
		log.Fatal(err)
	}
	if len(names) == 0 {
		log.Fatal("No up nodes!")
	}
	tbl := maglev.New(names)

	//un shard = un folder
	shards := make([][]string, 256)
	for s := range shards {
		key := maglev.ShardKey(s)
		shards[s] = tbl.Replicas(key, 3)
	}

	err = db.SaveShardMap(conn, shards)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("shard map saved: %d shards, %d nodes", len(shards), len(names))
}
