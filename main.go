package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/events", events)
	http.ListenAndServe("localhost:8080", nil)
}

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello world")
}

func events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	tokens := []string{"this", "is", "a", "live", "event"}
	for _, token := range tokens {
		content := fmt.Sprintf("data: %s\n\n", token)
		w.Write([]byte(content))
		w.(http.Flusher).Flush()
		time.Sleep(250 * time.Millisecond)
	}
}
