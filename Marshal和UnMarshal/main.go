package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	jsonStr := `
	{
	"id":123,
	"name":"Google",
	"country":"USA"
	}`

	c := Company{}
	_ = json.Unmarshal([]byte(jsonStr),&c)//解码到c
	fmt.Println(c)

	bytes,_:=json.Marshal(c)//c编码到bytes
	fmt.Println(string(bytes))

	bytes1,_:=json.MarshalIndent(c,"","  ")
	fmt.Println(string(bytes1))

}