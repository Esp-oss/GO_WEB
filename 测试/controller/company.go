package controller

import (
	"encoding/json"
	"model/model"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/companies",handleCompany)
}

func handleCompany(w http.ResponseWriter,r *http.Request){
	c:=model.Company{
		ID:123,
		Name:"Google",
		Country: "USA",
	}

	enc:=json.NewEncoder(w)
	enc.Encode(c)
}