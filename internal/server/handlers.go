package server

import (
	"DKVS/internal/utils"
	"encoding/json"
	"net/http"
)

type RequestKeyValue struct {
	Key   string
	Value string
}

// redirectIfWrongShard checks which shard owns the key and, if it is not the
// current one, redirects the client to the owning shard. Returns true if a
// redirect was issued.
func (s *Server) redirectIfWrongShard(w http.ResponseWriter, r *http.Request, key string) bool {
	shardIdx := utils.GetShard(key, s.NumberOfShards)
	if shardIdx == s.CurrentShardIdx {
		return false
	}
	addr, ok := s.ShardAddrs[shardIdx]
	if !ok {
		http.Error(w, "unknown shard", http.StatusInternalServerError)
		return true
	}
	// 307 keeps the method and body when the client follows the redirect.
	target := "http://" + addr + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusTemporaryRedirect)
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	var req RequestKeyValue
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if s.redirectIfWrongShard(w, r, req.Key) {
		return
	}
	err = s.Store.Put(req.Key, []byte(req.Value))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key parameter", http.StatusBadRequest)
		return
	}
	if s.redirectIfWrongShard(w, r, key) {
		return
	}
	value, err := s.Store.Get(key)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if value == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(value)
}
