package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type AuthResponse struct {
	User string `json:"user"`
	Ping string `json:"ping"`
}

func handleAuthMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := AuthResponse{
		User: "Luis Otavio Campos Mingati",
		Ping: "pong",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/auth/me", handleAuthMe)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server starting on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
