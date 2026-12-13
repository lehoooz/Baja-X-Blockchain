package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/lehoooz/Baja-X-Blockchain/internal/blockchain"
	"github.com/lehoooz/Baja-X-Blockchain/internal/store"
	"github.com/lehoooz/Baja-X-Blockchain/web"
)

// Server menghubungkan rantai blok, penyimpanan, dan HTTP API.
type Server struct {
	chain *blockchain.Chain
	store *store.JSONStore
}

func NewServer(chain *blockchain.Chain, st *store.JSONStore) *Server {
	return &Server{chain: chain, store: st}
}

// Handler mendaftarkan semua rute dashboard dan API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.Files))
	mux.HandleFunc("GET /api/blocks", s.handleBlocks)
	mux.HandleFunc("GET /api/leaderboard", s.handleLeaderboard)
	mux.HandleFunc("POST /api/events", s.handleAddEvent)
	mux.HandleFunc("POST /api/demo/tamper", s.handleTamper)
	mux.HandleFunc("POST /api/demo/reset", s.handleReset)
	return mux
}

func (s *Server) simpan() {
	if err := s.store.Save(s.chain.Blocks()); err != nil {
		log.Printf("gagal menyimpan rantai: %v", err)
	}
}

func kirimJSON(w http.ResponseWriter, status int, isi interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(isi)
}

func (s *Server) handleBlocks(w http.ResponseWriter, r *http.Request) {
	blocks := s.chain.Blocks()
	kirimJSON(w, http.StatusOK, map[string]interface{}{
		"valid":  s.chain.Valid(),
		"count":  len(blocks),
		"blocks": blocks,
	})
}

func (s *Server) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	kirimJSON(w, http.StatusOK, s.chain.Leaderboard())
}

var jenisDiizinkan = map[string]bool{
	blockchain.EventLevelEnter:   true,
	blockchain.EventSkin:         true,
	blockchain.EventBossDefeated: true,
	blockchain.EventSpeedrun:     true,
	blockchain.EventManual:       true,
}

func (s *Server) handleAddEvent(w http.ResponseWriter, r *http.Request) {
	var e blockchain.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		kirimJSON(w, http.StatusBadRequest, map[string]string{"error": "body JSON tidak valid"})
		return
	}
	if !jenisDiizinkan[e.Type] {
		kirimJSON(w, http.StatusBadRequest, map[string]string{"error": "jenis kejadian tidak dikenal"})
		return
	}
	if e.Type == blockchain.EventSpeedrun && (e.Player == "" || e.DurationSeconds <= 0) {
		kirimJSON(w, http.StatusBadRequest, map[string]string{"error": "speedrun butuh player dan duration_seconds lebih dari 0"})
		return
	}
	if e.Detail == "" {
		e.Detail = e.Type
	}
	blok := s.chain.AddEvent(e)
	s.simpan()
	kirimJSON(w, http.StatusCreated, blok)
}

func (s *Server) handleTamper(w http.ResponseWriter, r *http.Request) {
	s.chain.TamperDemo()
	s.simpan()
	kirimJSON(w, http.StatusOK, map[string]bool{"valid": s.chain.Valid()})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	s.chain.Reset()
	s.simpan()
	kirimJSON(w, http.StatusOK, map[string]bool{"valid": s.chain.Valid()})
}
