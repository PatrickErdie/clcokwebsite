package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Working!")
	router := http.NewServeMux()
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	http.ListenAndServe(":8080", router)
}

/*
Deployment for web server
Service
Ingress
*/
