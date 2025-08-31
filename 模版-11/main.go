package main

import (
	"html/template"
	"net/http"
)

func main() {
	
	http.HandleFunc("/home",func(w http.ResponseWriter, r *http.Request) {
		t, _ := template.ParseFiles("layout.html", "home.html")
		
		t.ExecuteTemplate(w,"layout","heelo world")
		//ExecuteTempalte的参数
		//Execute: 执行整个模板集合中的默认（根）模板。
        //ExecuteTemplate: 执行整个模板集合中你明确指定的某一个命名模板。
	})

	http.HandleFunc("/about",func(w http.ResponseWriter,r *http.Request){
		t,_ :=template.ParseFiles("layout.html","about.html")
		t.ExecuteTemplate(w,"layout","lqq")
	})


	http.ListenAndServe("localhost:8080",nil)
	//模版使用define需要结尾添加{{end}}
}