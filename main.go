package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)
var counter int
func main() {
	mux := http.NewServeMux()
    mux.HandleFunc("/", home)
	mux.HandleFunc("/incrementar", incrementar)
	mux.HandleFunc("/decrementar", decrementar)


	fmt.Println("Server started in Port:5000")
	log.Fatal(http.ListenAndServe(":5000", mux))
}

func home(w http.ResponseWriter, r *http.Request) {
	tmp:= template.Must(template.ParseFiles("index.html"))
	tmp.Execute(w, tmp)
}



func decrementar(w http.ResponseWriter, r *http.Request) {
	counter--
	w.Write([]byte(strconv.Itoa(counter)))
}

func incrementar(w http.ResponseWriter, r *http.Request) {
	counter++
	w.Write([]byte(strconv.Itoa(counter)))
}
