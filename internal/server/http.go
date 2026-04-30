package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"config_analyzer/internal/analyzer"
	"config_analyzer/internal/model"
)

type HTTPServer struct {
	analyzer *analyzer.Analyzer
	server   *http.Server
}

type analyzeResponse struct {
	Problems []model.Problem `json:"problems"`
	Count    int             `json:"count"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func StartHTTPServer(addr string) error {
	s := &HTTPServer{
		analyzer: analyzer.New(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /analyze", s.handleAnalyze)

	s.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	fmt.Printf("HTTP серевер запущен на порту: %s\n", addr)

	return s.server.ListenAndServe()
}

func (s *HTTPServer) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "cannot read body: " + err.Error()})
		return
	}

	problems, err := s.analyzer.AnalyzeBytes(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if problems == nil {
		problems = []model.Problem{}
	}

	writeJSON(w, http.StatusOK, analyzeResponse{
		Problems: problems,
		Count:    len(problems),
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
