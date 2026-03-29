package main

import (
	"net/http"
)

func main() {
	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {

		// For now, hard-code request ddta
		w.Write([]byte("Hello, World!"))
	})
	http.ListenAndServe(":8080", nil)
}