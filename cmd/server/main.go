package main

import (
	"log"
	"net/http"
	assets "the-shop"
	"the-shop/handlers"
)

func main() {
	http.Handle("/static/", http.FileServerFS(assets.StaticFS))

	http.HandleFunc("/{$}", handlers.Home)
	http.HandleFunc("/products/{uuid...}", handlers.Products)

	log.Fatal(http.ListenAndServe(handlers.GetEnv("BIND", "127.0.0.1:8080"), nil))
}
