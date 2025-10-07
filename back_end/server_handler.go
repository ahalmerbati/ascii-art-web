package back_end

import (
	"fmt"
	"log"
	"net/http"
	"text/template"
)

type ResultData struct {
	Text  string
	Font  string
	ASCII string
}

func StartServer() error {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", homeHandler)

	http.HandleFunc("/ascii-art", asciiArtHandler)

	fmt.Println("The server has started at http://localhost:8080")

	return http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	renderTemplate(w, "index.html", nil)
}

func asciiArtHandler(w http.ResponseWriter, request *http.Request) {
	// If the request method is not POST then it will redirect the user back to the home page (HTTP status code 303)
	if request.Method != http.MethodPost {
		http.Redirect(w, request, "/", http.StatusSeeOther)
		return
	}

	err := request.ParseForm()
	// If the ParseForm() resulted in an error like a network issue the server cannot process the request. (HTTP status code 400)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	text := request.FormValue("text-input")
	font := request.FormValue("font-choice")

	asciiArt, err := ProcessAscii(text, font)
	if err != nil {
		log.Printf("Error processing ASCII art: %v", err)
		// This is when a generic error occured on the server during the execution of the request. (HTTP status code 500)
		http.Error(w, fmt.Sprintf("Error generating art: %v", err), http.StatusInternalServerError)
		return
	}

	renderTemplate(w, "asciiart.html", ResultData{
		Text:  text,
		Font:  font,
		ASCII: asciiArt,
	})
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		log.Printf("Error parsing template %s: %v", tmpl, err)
		// This is when a generic error occured on the server during the execution of the request. (HTTP status code 500)
		http.Error(w, "Internal Server Error during rendering of files", http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}
