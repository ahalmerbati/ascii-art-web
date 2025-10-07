package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"ascii-art-web/back_end"
)

func main() {
	// Serve static files (CSS, JS, images)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	// Home page route
	http.HandleFunc("/", homeHandler)

	// Form submission route
	http.HandleFunc("/asciiart", asciiArtHandler)

	// Start server
	fmt.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "index.html", nil)
}

// ASCII art handler
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Parse form values
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text-input")
	font := r.FormValue("font-choice")

	// Generate ASCII art using your function
	asciiArt, err := back_end.Inputhandler(text, font)
	if err != nil {
		http.Error(w, "Error generating ASCII art", http.StatusInternalServerError)
		return
	}

	// Render result template
	renderTemplate(w, "asciiart.html", struct {
		Text  string
		Font  string
		ASCII string
	}{
		Text:  text,
		Font:  font,
		ASCII: asciiArt,
	})
}

// Template rendering helper
func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}