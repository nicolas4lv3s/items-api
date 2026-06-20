package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
	"github.com/nicolas4lv3s/items-api/handler"
	"github.com/nicolas4lv3s/items-api/store"
)

func main() {

	db, err := sql.Open("sqlite3", "database.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// create if it doesn't exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			quantity INTEGER NOT NULL
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	itemStore := store.NewItemStore(db)
	itemHandler := handler.NewItemHandler(itemStore)

	router := http.NewServeMux()

	// create a item
	router.HandleFunc("POST /items", itemHandler.CreateItem)

	// // list all items
	router.HandleFunc("GET /items", itemHandler.ListItems)
	//
	// // search for a item
	// router.HandleFunc("GET /items/{id}", itemHandler.SearchItem)
	//
	// // replace a item
	// router.HandleFunc("PUT /items/{id}", itemHandler.ReplaceItem)
	//
	// // delete a specific item
	// router.HandleFunc("DELETE /items/{id}", itemHandler.DeleteItem)

	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}
	log.Println("Listening server at " + server.Addr)
	log.Fatal(server.ListenAndServe())
}
