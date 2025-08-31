package main

import (
	"html/template"
	"time"
	"net/http"
)

type FunMap map[string]interface{}
//value是函数
//可以有任意数量的参数
//返回单个值的函数或者返回一个值和一个错误的函数
//key是函数名,value是函数本身

func main() {
	sever := http.Server{
		Addr: "localhost:8080",
	}
	http.HandleFunc("/process",process)
	sever.ListenAndServe()
}

func process(w http.ResponseWriter,r *http.Request){
funcMap := template.FuncMap{"fdate":formatDate}
//创建FuncMap，映射函数名和函数，将formatDate函数映射为fdate
t := template.New("tmpl.html").Funcs(funcMap)
//注册自定义函数
//必须在解析模板之前注册
//Funcs方法返回一个新的模板
t.ParseFiles("tmpl.html")
t.Execute(w,time.Now())
}

func formatDate(t time.Time) string {
	layout := "2006-01-02 15:04:05"
	return t.Format(layout)

}