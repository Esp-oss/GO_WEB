package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

func main() {
	templates := loadTemplates()
	//loadTemplates函数加载并解析模板文件，返回一个模板集合
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fileName := r.URL.Path[1:]
		//获取URL路径，去掉前面的斜杠
		
		// 如果路径为空，默认显示home页面
		if fileName == "" {
			fileName = "home.html"
		}
		
		// 如果路径不是以.html结尾，添加.html扩展名
		if !strings.HasSuffix(fileName, ".html") {
			fileName += ".html"
		}
		
		t := templates.Lookup(fileName)
		//Lookup方法用于在模板集合中查找指定名称的模板
		if t != nil {
			err := t.Execute(w, nil)
			//Execute方法将数据应用到模板，并将生成的内容写入到http
			if err != nil {
				log.Fatalln("执行模板错误:", err.Error())
				//log.Fatalln函数用于打印错误信息并终止程序
			}
		} else {
			w.WriteHeader(http.StatusNotFound)
			//WriteHeader方法用于设置HTTP响应的状态码
		}
	})

	//handle和handleFunc函数用于注册处理器函数
	//区别是handleFunc接受一个函数作为参数，而handle接受一个实现了http.Handler接口的对象
	http.Handle("/css/",http.FileServer(http.Dir("wwwroot")))
	//FileServer函数用于创建一个处理静态文件请求的处理器
	http.Handle("/img/",http.FileServer(http.Dir("wwwroot")))

	http.ListenAndServe(":8080", nil)
}

func loadTemplates() *template.Template {
	result := template.New("templates")
	//New函数创建一个新的、未命名的模板，并返回其指针。
	//New()的参数是模板的名称，可以为空字符串。	
	result,err := result.ParseGlob("templates/*.html")
	//ParseGlob函数用于解析匹配指定模式的所有模板文件，并将它们添加到模板集合中。
	//ParseGlob()的参数是一个文件路径模式，通常包含通配符*
	template.Must(result,err)
	//Must函数用于简化错误处理。如果传入的error不为nil，Must会引发恐慌(panic)，否则返回模板对象本身
	return result
	 
}