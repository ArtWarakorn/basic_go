package main

import (
	"context"
	"encoding/json"
	"net/http"
	"fmt"
	"log"
	"os"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type User struct {
	ID       int     `db:"id"        json:"id"`
	UserName string  `db:"user_name" json:"user_name"`
	Password string  `db:"password"  json:"-"`
	Balance  float64 `db:"balance"   json:"balance"`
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
	mux.HandleFunc("GET /users", getUsers)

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