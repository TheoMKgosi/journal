package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"database/sql"
	_ "modernc.org/sqlite"
)

type Entry struct {
	ID      int
	Title   string
	Content string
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
		tmpl.ExecuteTemplate(w, "base", nil)
	})

	http.HandleFunc("/entry", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			title := r.FormValue("title")
			content := r.FormValue("content")

			_, err := db.Exec("INSERT INTO entries (title, content) VALUES (?, ?)", title, content)
			if err != nil {
				http.Error(w, "Failed to save entry", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		tmpl.ExecuteTemplate(w, "base", nil)
	})


	log.Fatal(http.ListenAndServe(":8080", nil))
}
