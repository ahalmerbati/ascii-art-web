package back_end

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"text/template"
)

type ArtData struct {
	Text  string
	Font  string
	ASCII string
}

func StartServer() error {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "" {
			http.NotFound(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	})))

	http.HandleFunc("/", homeHandler)

	http.HandleFunc("/ascii-art", asciiArtHandler)

	http.HandleFunc("/save", saveHandler)

	fmt.Println("The server has started at http://localhost:8080")

	return http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if request.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	renderTemplate(w, "index.html", nil)
}

func asciiArtHandler(w http.ResponseWriter, request *http.Request) {
	// If the request method is not POST then it will redirect the user back to the home page (HTTP status code 303)
	if request.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	err := request.ParseForm()
	// If the ParseForm() resulted in an error like a network issue the server cannot process the request. (HTTP status code 400)
	if err != nil {
		http.Error(w, "400 Bad Request: Unable to parse form data.", http.StatusBadRequest)
		return
	}

	text := request.FormValue("text-input")
	font := request.FormValue("font-choice")

	asciiArt, err := ProcessAscii(text, font)

	if err != nil {
		errorMessage := err.Error()

		if strings.Contains(errorMessage, "maximum limit of 100 characters") || strings.Contains(errorMessage, "invalid character") {
			message := "400 Bad Request: "
			if strings.Contains(errorMessage, "maximum limit") {
				message = message + "Input text exceeds the maximum limit of 100 characters. Shorten your message and try again."
			} else {
				message = message + "Input contains invalid characters. Only printable ASCII characters and new lines are allowed."
			}
			http.Error(w, message, http.StatusBadRequest)
			return
		}
		log.Printf("Internal error processing ASCII art. (Font: %s): %v", font, err)
		http.Error(w, "500 Internal Server Error: Could not process ASCII art.", http.StatusInternalServerError)
		return
	}

	templateData := ArtData{
		Text:  text,
		Font:  font,
		ASCII: asciiArt,
	}

	renderTemplate(w, "asciiart.html", templateData)
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		log.Printf("Error parsing template %s: %v", tmpl, err)
		// This is when a generic error occured on the server during the execution of the request. (HTTP status code 500)
		http.Error(w, "500 Internal Server Error: Could not load template file.", http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "400 Bad Request: Unable to parse form data.", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text-input")
	font := r.FormValue("font-choice")
	ascii := r.FormValue("ascii-art")

	// Sets headers to trigger a download
	filename := fmt.Sprintf("%s_%s.txt", strings.ReplaceAll(text, " ", "_"), font)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// Writes file contents directly to response
	fileContent := ascii
	w.Write([]byte(fileContent))
}
