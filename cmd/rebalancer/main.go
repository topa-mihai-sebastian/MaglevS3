package main

import (
	"flag"
	"log"
	"os"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/db"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/maglev"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "print changes without saving")
	flag.Parse()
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

	old, err := db.LoadShardMap(conn)
	if err != nil {
		log.Fatal(err)
	}

	moved := 0
	for s := range shards {
		added, removed := diff(old[s], shards[s])
		if len(added) > 0 {
			moved += len(added)
			log.Printf("shard %3d: %v -> %v  +%v -%v", s, old[s], shards[s], added, removed)
		}
	}

	// asta este practic o optimizare pentru a nu muta toate cele 3 replici * 256 sharduri
	log.Printf("%d of %d copies to move", moved, 256 * 3)
	if *dryRun {
		return
	}

	err = db.SaveShardMap(conn, shards)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("shard map saved: %d shards, %d nodes", len(shards), len(names))
}

func diff(old, cur[]string) (added, removed []string) {
	inOld := map[string]bool{}
	inCur := map[string]bool{}

	for _, n := range old {
		inOld[n] = true
	}

	for _, n := range cur {
		inCur[n] = true
	}

	for _, n := range cur {
		if !inOld[n] {
			added = append(added, n)
		}
	}

	for _, n := range old {
		if !inCur[n] {
			removed = append(removed, n)
		}
	}

	return added, removed
}
