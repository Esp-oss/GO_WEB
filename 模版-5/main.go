package main

import (
	"net/http"
	"text/template"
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
	daysweeks := []string{"星期天","星期一","星期二","星期三","星期四","星期五","星期六"}
	t.Execute(w,daysweeks)
}