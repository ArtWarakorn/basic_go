package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type User struct {
	ID       int     `db:"id"        json:"id"`
	UserName string  `db:"user_name" json:"user_name"`
	Password string  `db:"password"  json:"password"`
	Balance  float64 `db:"balance"   json:"balance"`
}

type CreateUser struct {
	UserName string  `db:"user_name" json:"user_name"`
	Password string  `db:"password"  json:"password"`
}

var db *pgxpool.Pool

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("cannot load .env file")
	}
	connStr := os.Getenv("CONNECT_STRING")

	var err error
	db, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatalf("Connection failed: %v\n", err)
	}
	defer db.Close()

	fmt.Println("Connected to PostgreSQL!")

	mux := http.NewServeMux()

	//GET methods
	mux.HandleFunc("GET /users", getUsers)
	mux.HandleFunc("GET /users/{id}", getUsersId)

	//POST methods
	mux.HandleFunc("POST /users", postUsers)

	log.Println("server running at http://localhost8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	row, err := db.Query(r.Context(), "SELECT * FROM bank.accounts;")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	users, err := pgx.CollectRows(row, pgx.RowToStructByName[User])
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func getUsersId(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var u User
	err := db.QueryRow(r.Context(),"SELECT id, user_name, balance FROM bank.accounts WHERE id = $1", id).Scan(&u.ID, &u.UserName, &u.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("QueryRow error:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func postUsers(w http.ResponseWriter, r *http.Request) {
	var user CreateUser

	// Decode the incoming JSON payload
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Basic validation
	if user.UserName == "" || user.Password == "" {
		http.Error(w, "User name and password are required", http.StatusBadRequest)
		return
	}

	u := User{UserName: user.UserName, Password: user.Password, Balance: 0.0}
	query := `INSERT INTO bank.accounts(user_name, password) values ($1, $2) RETURNING id, balance;`
	err = db.QueryRow(r.Context(),query, user.UserName, user.Password).Scan(&u.ID, &u.Balance)
	if err != nil {
		log.Println("Database insert error:", err)
		http.Error(w, "Failed to insert user into database", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}