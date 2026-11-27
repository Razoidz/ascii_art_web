package main

import (
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
)

//go:embed static/*.html banners/*.txt
var content embed.FS

type PageData struct {
	Title  string
	Text   string
	Banner string
	Result string
}

func main() {
	// Serve CSS/JS from the static folder
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	http.HandleFunc("/", homeHandler) // Changed to root for better UX
	http.HandleFunc("/ascii", asciiHandler)

	fmt.Println("Server starting at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure we only handle the root path
	if r.URL.Path != "/" && r.URL.Path != "/index" {
		http.NotFound(w, r)
		return
	}

	render(w, "index.html", PageData{
		Title:  "ASCII GENERATOR",
		Banner: "standard",
	})
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    text := r.FormValue("text")
    bannerName := r.FormValue("banner")

    filepath := "banners/" + bannerName + ".txt"
    bannerData, err := content.ReadFile(filepath)
    if err != nil {
        http.Error(w, "Banner file not found in embedded filesystem", http.StatusNotFound)
        return
    }

    fontLines := strings.Split(strings.ReplaceAll(string(bannerData), "\r\n", "\n"), "\n")

    finalResult, err := generateAscii(text, fontLines)
    if err != nil {
        http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
        return
    }

    render(w, "index.html", PageData{
        Title:  "ASCII GENERATOR",
        Text:   text,
        Banner: bannerName,
        Result: finalResult,
    })
}

func generateAscii(text string, bannerLines []string) (string, error) {
    if text == "" {
        return "", nil
    }

    var result strings.Builder

    text = strings.ReplaceAll(text, "\r\n", "\n")
    lines := strings.Split(text, "\n")

    for _, line := range lines {
        if line == "" {
            result.WriteString("\n")
            continue
        }

		for row := 0; row < 8; row++ {
            for _, char := range line {

                if char < ' ' || char > '~' {
                    return "", fmt.Errorf("unsupported character: %q", char)
                }
                index := int(char-32)*9 + 1 + row
                
                if index < len(bannerLines) {
                    result.WriteString(bannerLines[index])
                }
            }
            result.WriteString("\n")
        }
    }

    return result.String(), nil
}

func render(w http.ResponseWriter, name string, data PageData) {
	// Parse templates from the embedded filesystem
	tmpl, err := template.ParseFS(content, "static/*.html")
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, "Execution error: "+err.Error(), http.StatusInternalServerError)
	}
}
