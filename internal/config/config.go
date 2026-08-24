package config

import "fmt"

type Shard struct {
	Name    string
	Idx     int
	Address string
}

type Config struct {
	Shards []Shard
}

// FindShard returns the shard with the given name and a map from shard idx to address.
func (c *Config) FindShard(name string) (Shard, map[int]string, error) {
	addrs := make(map[int]string)
	var current Shard
	found := false

	for _, s := range c.Shards {
		addrs[s.Idx] = s.Address
		if s.Name == name {
			current = s
			found = true
		}
	}

	if !found {
		return Shard{}, nil, fmt.Errorf("shard %q not found in config", name)
	}
	return current, addrs, nil
}
