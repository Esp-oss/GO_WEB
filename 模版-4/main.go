package main

import (
	"html/template"
	"math/rand"
	"net/http"
	"time"
)

func main() {

	sever := http.Server{
		Addr: ":8080",
	}

	http.HandleFunc("/process", process)
	sever.ListenAndServe()

}

func process(w http.ResponseWriter, r *http.Request) {
	t , _ :=template.ParseFiles("tmpl.html")
	rand.Seed(time.Now().Unix())
	t.Execute(w,rand.Intn(10)>5)
	//流程：先ParseFiles解析模板文件，生成模板对象t
	//然后调用Execute方法，将数据应用到模板，并将生成的内容写入到http响应中
	//Execute的第二个参数是传递给模板的数据，这里传递的是一个布尔值
}