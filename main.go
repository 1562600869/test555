package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Word struct {
	ID        int       `json:"id"`
	Word      string    `json:"word"`
	Meaning   string    `json:"meaning"`
	Example   string    `json:"example"`
	Mastered  int       `json:"mastered"`
	CreatedAt time.Time `json:"created_at"`
}

type Stats struct {
	Total      int `json:"total"`
	Mastered   int `json:"mastered"`
	ThisWeek   int `json:"this_week"`
	Unmastered int `json:"unmastered"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./vocabulary.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS words (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			word TEXT NOT NULL,
			meaning TEXT NOT NULL,
			example TEXT,
			mastered INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", serveIndex)
	http.HandleFunc("/static/", serveStatic)
	http.HandleFunc("/api/words", handleWords)
	http.HandleFunc("/api/words/", handleWord)
	http.HandleFunc("/api/words/review", handleReview)
	http.HandleFunc("/api/stats", handleStats)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile("./static/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	path := "." + r.URL.Path
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	if strings.HasSuffix(path, ".css") {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	} else if strings.HasSuffix(path, ".js") {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	}
	w.Write(data)
}

func handleWords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		search := r.URL.Query().Get("search")
		includeMastered := r.URL.Query().Get("include_mastered") == "true"

		query := "SELECT id, word, meaning, example, mastered, created_at FROM words WHERE 1=1"
		var args []interface{}

		if search != "" {
			query += " AND (word LIKE ? OR meaning LIKE ?)"
			args = append(args, "%"+search+"%", "%"+search+"%")
		}

		if !includeMastered {
			query += " AND mastered = 0"
		}

		query += " ORDER BY created_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var words []Word
		for rows.Next() {
			var word Word
			var example sql.NullString
			err := rows.Scan(&word.ID, &word.Word, &word.Meaning, &example, &word.Mastered, &word.CreatedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			word.Example = example.String
			words = append(words, word)
		}

		json.NewEncoder(w).Encode(words)

	case "POST":
		var word Word
		if err := json.NewDecoder(r.Body).Decode(&word); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if word.Word == "" || word.Meaning == "" {
			http.Error(w, "word and meaning are required", http.StatusBadRequest)
			return
		}

		var example sql.NullString
		if word.Example != "" {
			example = sql.NullString{String: word.Example, Valid: true}
		}

		result, err := db.Exec(
			"INSERT INTO words (word, meaning, example) VALUES (?, ?, ?)",
			word.Word, word.Meaning, example,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		id, _ := result.LastInsertId()
		word.ID = int(id)
		word.CreatedAt = time.Now()
		word.Mastered = 0

		json.NewEncoder(w).Encode(word)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleWord(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/words/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "PUT":
		var updates map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if len(updates) == 0 {
			http.Error(w, "no fields to update", http.StatusBadRequest)
			return
		}

		var setClauses []string
		var args []interface{}

		if v, ok := updates["word"]; ok {
			setClauses = append(setClauses, "word = ?")
			args = append(args, v.(string))
		}
		if v, ok := updates["meaning"]; ok {
			setClauses = append(setClauses, "meaning = ?")
			args = append(args, v.(string))
		}
		if v, ok := updates["example"]; ok {
			setClauses = append(setClauses, "example = ?")
			args = append(args, v.(string))
		}
		if v, ok := updates["mastered"]; ok {
			setClauses = append(setClauses, "mastered = ?")
			args = append(args, int(v.(float64)))
		}

		args = append(args, id)
		query := "UPDATE words SET " + strings.Join(setClauses, ", ") + " WHERE id = ?"

		_, err = db.Exec(query, args...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var updatedWord Word
		var example sql.NullString
		err = db.QueryRow("SELECT id, word, meaning, example, mastered, created_at FROM words WHERE id = ?", id).
			Scan(&updatedWord.ID, &updatedWord.Word, &updatedWord.Meaning, &example, &updatedWord.Mastered, &updatedWord.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		updatedWord.Example = example.String

		json.NewEncoder(w).Encode(updatedWord)

	case "DELETE":
		_, err = db.Exec("DELETE FROM words WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "GET" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var word Word
	var example sql.NullString
	err := db.QueryRow(`
		SELECT id, word, meaning, example, mastered, created_at 
		FROM words 
		WHERE mastered = 0 
		ORDER BY RANDOM() 
		LIMIT 1
	`).Scan(&word.ID, &word.Word, &word.Meaning, &example, &word.Mastered, &word.CreatedAt)

	if err == sql.ErrNoRows {
		json.NewEncoder(w).Encode(map[string]string{"message": "no words to review"})
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	word.Example = example.String
	json.NewEncoder(w).Encode(word)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "GET" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var stats Stats
	db.QueryRow("SELECT COUNT(*) FROM words").Scan(&stats.Total)
	db.QueryRow("SELECT COUNT(*) FROM words WHERE mastered = 1").Scan(&stats.Mastered)
	stats.Unmastered = stats.Total - stats.Mastered

	weekAgo := time.Now().AddDate(0, 0, -7)
	db.QueryRow("SELECT COUNT(*) FROM words WHERE created_at >= ?", weekAgo).Scan(&stats.ThisWeek)

	json.NewEncoder(w).Encode(stats)
}
