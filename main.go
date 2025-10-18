package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type User struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Stack string `json:"stack"`
}

type Response struct {
	Status    string `json:"status"`
	User      User   `json:"user"`
	Timestamp string `json:"timestamp"`
	Fact      string `json:"fact"`
}

type CatFact struct {
	Fact   string `json:"fact"`
	Length int    `json:"length"`
}

func main() {
	http.HandleFunc("/me", profileHandler)
	log.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Fetch cat fact
	catFact, err := getCatFact()
	if err != nil {
		http.Error(w, "Failed to fetch cat fact", http.StatusInternalServerError)
		log.Println("Failed to fetch cat fact:", err)
		return
	}

	// Create user data
	user := User{
		Email: "adjekoforiisrael@gmail.com",
		Name:  "Israel Adjekofori",
		Stack: "Go",
	}

	// Create response
	response := Response{
		Status:    "success",
		User:      user,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Fact:      catFact.Fact,
	}

	// Set content type and write response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func getCatFact() (*CatFact, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err := client.Get("https://catfact.ninja/fact")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var catFact CatFact
	if err := json.NewDecoder(resp.Body).Decode(&catFact); err != nil {
		return nil, err
	}

	return &catFact, nil
}
