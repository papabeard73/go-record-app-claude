package main

import (
	"html/template"
	"log"
	"net/http"
)

func main() {
	// Static files handler
	fs := http.FileServer(http.Dir("./static/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Main page handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Received request: %s %s", r.Method, r.URL.Path)
		tmpl := template.Must(template.New("layout.html").Funcs(template.FuncMap{
			"eq": func(a, b string) bool { return a == b },
		}).ParseFiles("templates/layout.html", "templates/goal_list.html"))
		err := tmpl.ExecuteTemplate(w, "layout.html", nil)
		if err != nil {
			http.Error(w, "テンプレート描画エラー", http.StatusInternalServerError)
			log.Println("execute error:", err)
		}
	})

	// Start server
	port := ":8080"
	log.Printf("Starting server on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
