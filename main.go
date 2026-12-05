package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"

	_ "github.com/joho/godotenv/autoload"
	_ "modernc.org/sqlite"
)

type Entry struct {
	ID      int
	Title   string
	Content string
}

type JournalPage struct {
	Entries []Entry
}

type EntryPage struct {
	Journal Entry
	Summary string
}

func main() {
	log.Println("The beginning of journalling")

	// Database connection
	db, err := sql.Open("sqlite", "./journal.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Static Assets
	fs := http.FileServer(http.Dir("assets/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	tmpl := template.Must(template.ParseFiles("ui/base.html", "ui/entry-add.html", "ui/entry.html", "ui/sidebar.html"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, title, content FROM entries")
		if err != nil {
			log.Println(err)
			http.Error(w, "Failed", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		if err != nil {
			log.Println(err)
			http.Error(w, "Failed to get entries", http.StatusInternalServerError)
			return
		}

		var Entries []Entry
		for rows.Next() {
			var e Entry

			if err := rows.Scan(&e.ID, &e.Title, &e.Content); err != nil {
				log.Println(err)
				return
			}

			Entries = append(Entries, e)

		}
		if err := rows.Err(); err != nil {
			log.Println(err)
			return
		}

		data := JournalPage{Entries: Entries}

		if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
			log.Printf("Failed to render journal page: %v", err)
		}
	})

	http.HandleFunc("/entry", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			title := r.FormValue("title")
			content := r.FormValue("content")

			// Use AI to make title

			_, err := db.Exec("INSERT INTO entries (title, content) VALUES (?, ?)", title, content)
			if err != nil {
				log.Println(err)
				http.Error(w, "Failed to save entry", http.StatusInternalServerError)
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err != nil {
			log.Print(err)
		}
	})

	http.HandleFunc("/entry/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		var e Entry
		err := db.QueryRow("SELECT id, title, content FROM entries WHERE id = ?", id).Scan(&e.ID, &e.Title, &e.Content)
		if err != nil {
			log.Print(err)
			http.Error(w, "Failed to get entry", http.StatusInternalServerError)
		}

		var s string
		err = db.QueryRow("SELECT content FROM summary WHERE entries_id = ?", id).Scan(&s)
		if err != nil {
			log.Print(err)
			http.Error(w, "Failed to get AI summary", http.StatusInternalServerError)
		}

		data := EntryPage{
			Journal: e,
			Summary: s,
		}
		tmpl.ExecuteTemplate(w, "entry", data)
	})

	http.HandleFunc("/entry/ai/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		var text string
		db.QueryRow("SELECT content FROM entries WHERE id = ?", id).Scan(&text)

		// AI part
		body, _ := json.Marshal(map[string]any{
			"model": "google/gemini-3.1-flash-lite",
			"input": text + "Create a summary of the journal",
		})

		req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/responses", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+os.Getenv("OPENROUTER_API_KEY"))
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Print(err)
		}

		defer resp.Body.Close()

		var response struct {
			Status string `json:"status"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
			Output []struct {
				Type    string `json:"type"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"output"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			log.Print(err)
		}

		if response.Status != "completed" {
			if response.Error != nil {
				log.Print(response.Error.Message)
			}
		}

		for _, item := range response.Output {
			if item.Type != "message" {
				continue
			}
			for _, part := range item.Content {
				if part.Type == "output_text" && part.Text != "" {
					log.Println(part.Text)
					_, err := db.Exec("INSERT INTO summary (content, entries_id) VALUES (?, ?)", part.Text, id)
					if err != nil {
						log.Print(err)
						http.Error(w, "Failed to insert summary", http.StatusInternalServerError)
					}
					return
				}
			}
		}

	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
