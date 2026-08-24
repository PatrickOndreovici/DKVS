package server

import (
	"DKVS/internal/store"
	"net/http"
)

type Server struct {
	Addr            string
	Store           *store.Store
	NumberOfShards  int
	CurrentShardIdx int
	ShardAddrs      map[int]string
}

func NewServer(addr string, store *store.Store, numberOfShards, currentShardIdx int, shardAddrs map[int]string) *Server {
	return &Server{
		Addr:            addr,
		Store:           store,
		NumberOfShards:  numberOfShards,
		CurrentShardIdx: currentShardIdx,
		ShardAddrs:      shardAddrs,
	}
}

func (s *Server) Run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /get", s.handleGet)
	mux.HandleFunc("POST /put", s.handlePut)
	return http.ListenAndServe(s.Addr, mux)
}
