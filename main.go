package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	 flag.Parse()

	 http.HandleFunc("/", home)
	 http.HandleFunc("/events", events)
	 http.ListenAndServe(":8080", nil)
}


func home(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("index.html")

	if err != nil {
		log.Fatalf("couldnt real index.html")
	}

	
	fmt.Fprintln(w, string(data))
}

func events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")

	messages := []string{"This", "is", "\"realtime\""}

	for _, message := range messages {
		content := fmt.Sprintf("data: %s\n\n", message)
 w.Write([]byte(content))
		w.(http.Flusher).Flush()

		time.Sleep(time.Millisecond * 200)
	}
}
