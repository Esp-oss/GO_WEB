package main

import (
	"text/template"
	//text/template是Go语言标准库中的一个包，用于处理文本模板。
	"net/http"
)

func main(){
	server:=http.Server{
		Addr:":8080",
	}
	http.HandleFunc("/process",process)
	server.ListenAndServe()
}

func process(w http.ResponseWriter,r *http.Request){
	t,_:=template.ParseFiles("tmpl.html")
	//ParseFiles函数用于解析指定的模板文件，并返回一个模板对象。
	t.Execute(w,"Hello World!")
	//Execute方法将数据应用到解析后的模板，并将生成的内容写入到指定的io.Writer中，这里是HTTP响应的写入器w。
}