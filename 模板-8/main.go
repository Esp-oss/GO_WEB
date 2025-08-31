package main


import (	
	"html/template"
	"net/http"
)
type PageData struct {
    Items []Item
}

type Item struct {
    Title       string
    Description string
}

func main() {
	sever := http.Server{
		Addr: "localhost:8080",
	}
	http.HandleFunc("/process",process)
	sever.ListenAndServe()

}

func process(w http.ResponseWriter,r *http.Request){
	data := PageData{
		Items: []Item{
			{Title: "Item 1", Description: "Description for Item 1"},
			{Title: "Item 2", Description: "Description for Item 2"},
			{Title: "Item 3", Description: "Description for Item 3"},
		},
	}
	//模版使用range迭代数据切片
	//在tmpl.html中使用{{range .Items}}...{{end}}来迭
	// <div>
    //         {{range $index, $element := .Items}}
    //             <div class="item">
    //                 <p>{{ $index }}:</p>
    //                 <h2>{{ $element.Title }}</h2>
    //                 <p>{{ $element.Description }}</p>
    //             </div>
    //         {{end}}
    //     </div>
	//这里index是索引，element是当前元素,.Items是传递给模板的数据切片
	//元素.Title和.Description访问结构体字段
	t,_ :=template.ParseFiles("tmpl.html")
	t.Execute(w,data)
}