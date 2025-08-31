package controller

import (
	"html/template"
	"net/http"
	"regexp"
	"strconv"
)

func registerCompanyRoutes() {
	http.HandleFunc("/companies",handleCompanies)
	http.HandleFunc("/companies/",handleCompany)
}

func handleCompanies(w http.ResponseWriter,r *http.Request) {
	t,_:=template.ParseFiles("layout.html","companies.html")
	t.ExecuteTemplate(w,"layout",nil)
}

func handleCompany(w http.ResponseWriter,r *http.Request) {
	t,_:=template.ParseFiles("layout.html","company.html")

	pattern,_:=regexp.Compile(`/companies/(\d+)`)
	/*
	将正则表达式字符串编译成一个可重用的 Regexp 对象，用于后续的模式匹配操作。
	参数：
	pattern string：要编译的正则表达式字符串
	返回值：(*Regexp, error) - 编译后的正则表达式对象和可能的错误
	*/
	matches :=pattern.FindStringSubmatch(r.URL.Path)
	/*
	在字符串中查找与正则表达式匹配的子串，并返回所有捕获组（括号内的匹配内容）。
	参数：
	s string：要搜索的字符串
	返回值：[]string - 匹配结果的切片，第一个元素是整个匹配，后续元素是各个捕获组
	*/
	if len(matches)>0 {
		companyID,_:=strconv.Atoi(matches[1])
		//将字符串转换为整数（ASCII to Integer）。
		t.ExecuteTemplate(w,"layout",companyID)
	}else{
		w.WriteHeader(http.StatusNotFound)
	}
}