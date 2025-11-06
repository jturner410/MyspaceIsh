package main

import (
	"fmt"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/blog-post/", postHandler) // Example for individual post

	fmt.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Testing, testing, read all about it!"))
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Testing for cool kids."))
}
