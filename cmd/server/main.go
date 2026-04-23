package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"snakeai/internal/sim"
)

func main() {
	simulation := sim.New()
	go simulation.Run()

	mux := http.NewServeMux()

	// Serve static files
	mux.Handle("/", http.FileServer(http.Dir("web")))

	// GET /api/state
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		state := simulation.GetState()
		json.NewEncoder(w).Encode(state)
	})

	// POST /api/control  body: {"cmd":"play"|"pause"|"stop"}
	mux.HandleFunc("/api/control", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var body struct {
			Cmd string `json:"cmd"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		simulation.SendControl(body.Cmd)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})

	// POST /api/settings
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var cfg sim.Settings
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		// Validate & clamp
		if cfg.PopSize < 10 {
			cfg.PopSize = 10
		}
		if cfg.PopSize > 500 {
			cfg.PopSize = 500
		}
		if cfg.GridSize < 10 {
			cfg.GridSize = 10
		}
		if cfg.HiddenSize < 4 {
			cfg.HiddenSize = 4
		}
		if cfg.FPS < 1 {
			cfg.FPS = 1
		}
		if cfg.FPS > 60 {
			cfg.FPS = 60
		}
		simulation.ApplySettings(cfg)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
