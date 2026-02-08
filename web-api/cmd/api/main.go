package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API"))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

func about(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("John Doe"))
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format(time.RFC3339)
	w.Write([]byte(currentTime))
}

func random(w http.ResponseWriter, r *http.Request) {
	randomNumber := rand.Intn(100)
	w.Write([]byte(fmt.Sprintf("%d", randomNumber)))
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/health", health)
	http.HandleFunc("/about", about)
	http.HandleFunc("/time", timeHandler)
	http.HandleFunc("/random", random)

	fmt.Println("Server starting on port 4000...")
	log.Fatal(http.ListenAndServe(":4000", nil))
}