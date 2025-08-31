package middleware

import "net/http"

//中间件
type AuthMiddleware struct {
	Next http.Handler
}

func (am *AuthMiddleware)ServeHTTP(w http.ResponseWriter,r *http.Request){
	if am.Next == nil{
		am.Next=http.DefaultServeMux
	}

	//验证http报文的header部分的Authorization字段是否有值，进行身份验证
	auth := r.Header.Get("Authorization")
	if auth != ""{
		//验证通过进行http服务
		am.Next.ServeHTTP(w,r)
	}else{
		//未通过验证
		w.WriteHeader(http.StatusUnauthorized)
	}
}

