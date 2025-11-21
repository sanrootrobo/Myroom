package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"io/fs"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed templates/* static/* drawer.db
var embeddedFiles embed.FS

var db *sql.DB
var tpl *template.Template

type Item struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Drawer string `json:"drawer"`
}

func main() {
	// ✅ Step 1: Ensure database exists locally
	dbPath := "./drawer.db"
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		err := extractEmbeddedDB(dbPath)
		if err != nil {
			log.Fatalf("❌ Failed to extract embedded DB: %v", err)
		}
		log.Println("📦 Extracted embedded SQLite DB")
	}

	// ✅ Step 2: Open the local SQLite database
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	// ✅ Step 3: Load templates from embedded FS
	tpl = template.Must(template.ParseFS(embeddedFiles, "templates/*.html"))

	// ✅ Step 4: Serve static files from embedded FS
	staticFS, err := fs.Sub(embeddedFiles, "static")
	if err != nil {
	    log.Fatal(err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// ✅ Step 5: Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/all", allHandler)
	http.HandleFunc("/bulk", bulkAddHandler)

	log.Println("✅ SQLite ready")
	log.Println("🚀 Server running on http://0.0.0.0:8081")
	http.ListenAndServe("0.0.0.0:8081", nil)
}

// Extracts embedded drawer.db to the filesystem
func extractEmbeddedDB(path string) error {
	src, err := embeddedFiles.Open("drawer.db")
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(path)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, drawer FROM items ORDER BY id DESC")
	if err != nil {
		http.Error(w, "DB error", 500)
		return
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		rows.Scan(&it.ID, &it.Name, &it.Drawer)
		items = append(items, it)
	}

	tpl.ExecuteTemplate(w, "index.html", items)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(r.URL.Query().Get("q"))
	rows, err := db.Query("SELECT id, name, drawer FROM items WHERE LOWER(name) LIKE ? ORDER BY id DESC", "%"+q+"%")
	if err != nil {
		http.Error(w, "DB error", 500)
		return
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		rows.Scan(&it.ID, &it.Name, &it.Drawer)
		items = append(items, it)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", 405)
		return
	}

	var it Item
	err := json.NewDecoder(r.Body).Decode(&it)
	if err != nil {
		http.Error(w, "Bad request", 400)
		return
	}

	if it.Name == "" || len(it.Drawer) != 1 {
		http.Error(w, "Invalid input", 400)
		return
	}

	_, err = db.Exec("INSERT INTO items (name, drawer) VALUES (?, ?)", it.Name, strings.ToUpper(it.Drawer))
	if err != nil {
		http.Error(w, "DB insert error", 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func allHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, drawer FROM items ORDER BY id DESC")
	if err != nil {
		http.Error(w, "DB error", 500)
		return
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		rows.Scan(&it.ID, &it.Name, &it.Drawer)
		items = append(items, it)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func bulkAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", 405)
		return
	}

	var items []Item
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	tx, _ := db.Begin()
	stmt, _ := tx.Prepare("INSERT INTO items (name, drawer) VALUES (?, ?)")
	defer stmt.Close()

	for _, it := range items {
		if it.Name == "" || len(it.Drawer) != 1 {
			continue
		}
		stmt.Exec(it.Name, strings.ToUpper(it.Drawer))
	}
	tx.Commit()
	w.WriteHeader(http.StatusCreated)
}

