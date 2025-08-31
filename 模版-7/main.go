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
	t,_ :=template.ParseFiles("t1.html","t2.html")
	t.Execute(w,template.HTML("<b>LQQ</b>"))
	//template.HTML函数用于将字符串标记为HTML内容，防止在模板中被转义
	
	//{{template "t2.html" .}}  //在t1.html中包含t2.html模板，并传递数据
	//.代表传递给模板的数据，这里是"<b>LQQ</b>"
}

