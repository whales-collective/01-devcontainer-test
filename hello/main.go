package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func htmlHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html := `<!DOCTYPE html>
<html>
<head>
	<title>Hello</title>
</head>
<body>
	<h1>Welcome</h1>
	<p>Hello World</p>
</body>
</html>`
	fmt.Fprint(w, html)
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := Response{
		Message: "Hello from JSON API",
		Status:  "success",
	}
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/", htmlHandler)
	http.HandleFunc("/api/data", jsonHandler)

	port := ":8080"
	fmt.Printf("Server started sur http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}