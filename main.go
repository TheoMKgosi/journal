package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"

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

func main() {
	fmt.Println("The beginning of journalling")

	db, err := sql.Open("sqlite", "./journal.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tmpl := template.Must(template.ParseFiles("ui/base.html", "ui/entry.html", "ui/sidebar.html"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, title, content FROM entries")
		if err != nil {
			fmt.Println(err)
			http.Error(w, "Failed", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		if err != nil {
			fmt.Println(err)
			http.Error(w, "Failed to get entries", http.StatusInternalServerError)
			return
		}

		var Entries []Entry
		for rows.Next() {
			var e Entry

			if err := rows.Scan(&e.ID, &e.Title, &e.Content); err != nil {
				fmt.Println(err)
				return
			}

			Entries = append(Entries, e)

		}
		if err := rows.Err(); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("%#v", Entries)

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
				fmt.Println(err)
				http.Error(w, "Failed to save entry", http.StatusInternalServerError)
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := tmpl.ExecuteTemplate(w, "base", JournalPage{}); err != nil {
			log.Printf("Failed to render entry page: %v", err)
		}
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
