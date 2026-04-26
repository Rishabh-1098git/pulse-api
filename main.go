package main

import (
	"fmt"
	"log"
	"net/http"
	"pulseapi/checker"
	"pulseapi/handler"
	"pulseapi/middleware"
	"pulseapi/store"
)

func main() {
	fmt.Println("pusleapi starting ...")
	// db connection
	db, err := store.Connect()
	if err != nil {
		log.Fatal("DB connect failed:", err)
	}
	fmt.Println("Connected to PostgreSQL")

	// table creations
	err = store.CreateTables(db)
	if err != nil {
		log.Fatal("CreatedTables failed:", err)
	}
	fmt.Println("Table created successfully")

	//go routine jo time ticker hai 30 sec pr api check start karega
	go checker.Start(db)

	// handler jo incoming request ko handle karega
	h := handler.NewTargetHandler(db)

	mux := http.NewServeMux()
	corsHandler := middleware.CORS(mux)

	// target prr GET aur post methods
	mux.HandleFunc("/targets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			h.AddTarget(w, r)
		case "GET":
			h.GetAll(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	},
	)

	mux.HandleFunc("/targets/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			h.GetHistory(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.ListenAndServe(":8080", corsHandler)
	fmt.Println("Server running at port 8080")
}
