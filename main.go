package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// ===== User 関連 =====

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// ユーザー一覧（グローバル変数）
var users = []User{
	{ID: 1, Name: "Rin", Role: "engineer"},
	{ID: 2, Name: "Kan", Role: "designer"},
}

var nextID = 3

// GET /users
func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("users count:", len(users))

	if err := json.NewEncoder(w).Encode(users); err != nil {
		log.Println("encode error:", err)
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

// POST /add
func addUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newUser User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	newUser.ID = nextID
	nextID++

	users = append(users, newUser)

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(newUser); err != nil {
		log.Println("encode error:", err)
	}
}

func main() {
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/add", addUserHandler)

	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
