package controller

import (
    "net/http"
)

// 注册路由
func RegisterRoutes() {

	//静态资源
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("public/css"))))
	// 更通用的静态文件服务
    http.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	registerCompanyRoutes()
	registerHomeRoutes()
	registerAboutRoutes()
	registerContactRoutes()
}