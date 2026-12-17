// Local HTTP server, 127.0.0.1 only, standard library only.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const Porta = 11200
const Versao = "1.0.0"

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "not found"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1120", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "not found"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1_000_001))
		if err != nil || len(body) > 1_000_000 {
			writeJSON(w, 400, map[string]any{"ok": false, "error": "request body too large (max 1 MB)"})
			return
		}
		checkins, err := ParseCheckins(body)
		if err == nil {
			var a Analysis
			a, err = Analyze(checkins)
			if err == nil {
				writeJSON(w, 200, a)
				return
			}
		}
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
	})
	return mux
}

func Serve(port int) error {
	fmt.Printf("ARA 1120 Anxiety Companion %s at http://127.0.0.1:%d/ (local only)\n", Versao, port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), Handler())
}
