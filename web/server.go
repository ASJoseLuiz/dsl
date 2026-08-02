package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"simlamb/engine"
	"text/template"
	"time"
)

func Serve(addr string, eng *engine.Engine) error {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("web/templates/index.html"))
		tmpl.Execute(w, nil)
	})

	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		streamHandler(w, r, eng)
	})

	return http.ListenAndServe(addr, mux)
}

func streamHandler(w http.ResponseWriter, r *http.Request, eng *engine.Engine) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)

	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			eng.Step()
			data, err := json.Marshal(eng.Frame())
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}
