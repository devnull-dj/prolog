package main

import (
	"log"

	"github.com/devnull-dj/proglog/internal/server"
)



func main(){
	srv := server.NewHTTPServer(":8080")
	log.Fatal(srv.ListenAndServe())
}
