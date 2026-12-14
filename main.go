package main

import (
	"go3d/bootstrap/api"
	"log"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	api := api.NewAPI(":8080")

	log.Println("API listening on :8080")

	if err := api.Server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
