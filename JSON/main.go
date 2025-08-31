package main

import (
	"encoding/json" // 需要添加这个导入
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/companies", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost: // 判断是否为post请求
			dec := json.NewDecoder(r.Body) // 对http的body部分解码
			company := Company{}
			err := dec.Decode(&company) // 解码内容到company中
			if err != nil {
				log.Println(err.Error())
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			enc := json.NewEncoder(w)
			err = enc.Encode(company)
			if err != nil {
				log.Println(err.Error())
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	
	http.ListenAndServe(":8080", nil)
}