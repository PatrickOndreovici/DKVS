package main

import (
	"DKVS/internal/config"
	"DKVS/internal/server"
	"DKVS/internal/store"
	"flag"
	"log"

	"github.com/BurntSushi/toml"
)

var (
	dbLocation = flag.String("db-location", "", "Location of the database")
	configFile = flag.String("config-file", "sharding.toml", "Location of the config file")
	shard      = flag.String("shard", "", "Shard to use")
)

func parseFlags() {
	flag.Parse()
	if *dbLocation == "" {
		log.Fatal("Please provide a database location")
	}
	if *configFile == "" {
		*configFile = "sharding.toml"
	}
	if *shard == "" {
		log.Fatal("Please provide a shard")
	}
}

func main() {
	parseFlags()

	var c config.Config

	_, err := toml.DecodeFile(*configFile, &c)
	if err != nil {
		log.Fatal(err)
	}

	currentShard, shardAddrs, err := c.FindShard(*shard)
	if err != nil {
		log.Fatal(err)
	}

	st, err := store.NewStore(*dbLocation)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	log.Printf("Starting shard %q (idx=%d) on %s", currentShard.Name, currentShard.Idx, currentShard.Address)

	sv := server.NewServer(currentShard.Address, st, len(c.Shards), currentShard.Idx, shardAddrs)
	err = sv.Run()
	if err != nil {
		log.Fatal(err)
	}
}
