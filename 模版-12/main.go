package main

import (
	"html/template"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("./stactics"))
	http.Handle("/stactics/", http.StripPrefix("/stactics/", fs))


	http.HandleFunc("/home",func(w http.ResponseWriter, r *http.Request) {
		t, _ := template.ParseFiles("./templates/layout.html", "./templates/home.html")
		
		t.ExecuteTemplate(w,"layout","Hello world")
		//ExecuteTempalte的参数
		//Execute: 执行整个模板集合中的默认（根）模板。
        //ExecuteTemplate: 执行整个模板集合中你明确指定的某一个命名模板。
	})

	http.HandleFunc("/about",func(w http.ResponseWriter,r *http.Request){
		t,_ :=template.ParseFiles("./templates/layout.html","./templates/about.html")
		t.ExecuteTemplate(w,"layout","回避型依恋人格")
	})
	http.HandleFunc("/contact",func(w http.ResponseWriter,r *http.Request){
		t,_ :=template.ParseFiles("./templates/layout.html")
		t.ExecuteTemplate(w,"layout","LQQ")
	})

	http.ListenAndServe("0.0.0.0:8080",nil)
	//模版使用define需要结尾添加{{end}}
}