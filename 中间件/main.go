package main

import(
	"net/http"
	"encoding/json"
	"GOWEB/middleware"//"go.mod的包名/目标包名"
)

func main()  {
	http.HandleFunc("/companies",func(w http.ResponseWriter,r *http.Request){
		c := Company{
			ID:123,
			Name:"Google",
			Country:"USA",
		}

		enc :=json.NewEncoder(w)
		enc.Encode(c)
	})

	http.ListenAndServeTLS("localhost:8080",new(middleware.AuthMiddleware))


}