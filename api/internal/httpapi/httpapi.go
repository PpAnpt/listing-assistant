// Package httpapi เป็น HTTP layer ของ API ตาม docs/api.md
package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
)

// Pinger เช็กว่าฐานข้อมูลยังเชื่อมต่อได้ (store.Store ใช้ interface นี้)
type Pinger interface {
	Ping(ctx context.Context) error
}

type Server struct {
	DB     Pinger
	AIMode string
}

func NewServer(db Pinger, aiMode string) *Server {
	return &Server{DB: db, AIMode: aiMode}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	return mux
}

type healthzResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
	AIMode string `json:"aiMode"`
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	status := "ok"
	if err := s.DB.Ping(r.Context()); err != nil {
		dbStatus = "error"
		status = "degraded"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(healthzResponse{
		Status: status,
		DB:     dbStatus,
		AIMode: s.AIMode,
	})
}
