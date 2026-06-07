package main

import (
	"github.com/nicolas4lv3s/items-api/handler"
	"github.com/nicolas4lv3s/items-api/store"
	"log"
	"net/http"
)

func main() {

	itemStore := store.NewItemStore()
	itemHandler := handler.NewItemHandler(itemStore)
 
	router := http.NewServeMux()

	// create a item
	router.HandleFunc("POST /items", itemHandler.CreateItem)

	// list all items
	router.HandleFunc("GET /items", itemHandler.ListItems)

	// search for a item
	router.HandleFunc("GET /items/{id}", itemHandler.SearchItem)

	// replace a item
	router.HandleFunc("PUT /items/{id}", itemHandler.ReplaceItem)

	// delete a specific item
	router.HandleFunc("DELETE /items/{id}", itemHandler.DeleteItem)

	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}
	log.Println("Listening server at " + server.Addr)
	log.Fatal(server.ListenAndServe())
}
