package main

import (
	"html/template"
	"net/http"
)

func main() {
	sever := http.Server{
		Addr: "localhost:8080",
	}
	http.HandleFunc("/process",process)
	sever.ListenAndServe()
	
}

func process(w http.ResponseWriter,r *http.Request){
	t,_ :=template.ParseFiles("tmpl.html")
	t.Execute(w,"LQQ")
}