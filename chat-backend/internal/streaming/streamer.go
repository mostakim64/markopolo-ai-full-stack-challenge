package streaming

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func StreamJSON(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	data, _ := json.MarshalIndent(payload, "", "  ")

	for _, b := range data {
		fmt.Fprintf(w, "data: %c\n\n", b)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(10 * time.Millisecond) // simulate streaming
	}
}
