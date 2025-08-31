package main

import (
	"GOWEB/middleware" //"go.mod的包名/目标包名"
	"encoding/json"
	"net/http"
	"time"
)

func main()  {
	http.HandleFunc("/companies",func(w http.ResponseWriter,r *http.Request){
		c := Company{
			ID:123,
			Name:"Google",
			Country:"USA",
		}
		//阻塞4秒
		time.Sleep(4*time.Second)
		
		enc :=json.NewEncoder(w)
		enc.Encode(c)
	})

	http.ListenAndServe("localhost:8080",
	&middleware.TimeoutMiddleware{
		Next: &middleware.AuthMiddleware{
			Next: http.DefaultServeMux,
		},
	})
	//链式调用,Next：用于指定下一个Handler是谁，如果没有指定根据
	// if tm.Next==nil{
	// 	tm.Next =http.DefaultServeMux
	// 默认处理器
	// }
	//指定为默认Handler处理器


}