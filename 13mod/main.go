package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("Welcome to Mod learning....")
	r := mux.NewRouter()
	r.HandleFunc("/", homeServer).Methods("Get")
	fmt.Println("Server is getting started on port 4000...")
	log.Fatal(http.ListenAndServe(":4000", r))
}

func homeServer(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Hello Welcome to Go Learning</h1>"))
}
