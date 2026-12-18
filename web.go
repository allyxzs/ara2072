
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 20720

type notebookReq struct {
	Lang        string    `json:"lang"`
	Sessions    []Session `json:"sessions"`
	GripN       *float64  `json:"grip_n"`
	FeedbackMs  *float64  `json:"feedback_ms"`
	SuccessRate *float64  `json:"success_rate"`
	Fatigue     *float64  `json:"fatigue"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara2072", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, Demo(r.URL.Query().Get("lang")))
	})
	mux.HandleFunc("/api/notebook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req notebookReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		sessions := req.Sessions
		if len(sessions) == 0 && req.GripN != nil {
			s := Session{GripN: *req.GripN}
			if req.FeedbackMs != nil {
				s.FeedbackMs = *req.FeedbackMs
			}
			if req.SuccessRate != nil {
				s.SuccessRate = *req.SuccessRate
			}
			if req.Fatigue != nil {
				s.Fatigue = *req.Fatigue
			}
			sessions = []Session{s}
		}
		writeJSON(w, Notebook(sessions, req.Lang))
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 2072 em http://127.0.0.1:%d\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
