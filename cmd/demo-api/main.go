package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type user struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

var users = map[int]user{
	1: {ID: 1, Name: "Ada Lovelace", Email: "ada@example.test", Active: true},
	2: {ID: 2, Name: "Grace Hopper", Email: "grace@example.test", Active: true},
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/clock", clock)
	mux.HandleFunc("/slow", slow)
	mux.HandleFunc("/users", listUsers)
	mux.HandleFunc("/users/", getUser)

	log.Printf("demo API listening on :%s (bug mode: %s)", port, bugMode())
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func bugMode() string { return os.Getenv("DEMO_BUG_MODE") }

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "invalid user id"})
		return
	}
	found, ok := users[id]
	if !ok {
		if bugMode() == "status-change" {
			panic("user lookup failed")
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "User not found"})
		return
	}

	result := map[string]any{"id": found.ID, "name": found.Name, "email": found.Email, "active": found.Active}
	if bugMode() == "missing-field" {
		delete(result, "active")
	}
	if bugMode() == "type-change" {
		result["active"] = strconv.FormatBool(found.Active)
	}
	writeJSON(w, http.StatusOK, result)
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	items := make([]map[string]any, 0, len(users))
	for _, found := range users {
		name := found.Name
		if bugMode() == "value-change" {
			name = fmt.Sprintf("User %d", found.ID)
		}
		items = append(items, map[string]any{"id": found.ID, "name": name, "email": found.Email, "active": found.Active})
		if len(items) == limit {
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func clock(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"now": time.Now().UTC().Format(time.RFC3339Nano)})
}

func slow(w http.ResponseWriter, _ *http.Request) {
	if bugMode() == "latency-change" {
		time.Sleep(150 * time.Millisecond)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
