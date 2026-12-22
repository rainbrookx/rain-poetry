package main

import (
	"io/fs"
	"log"
	"net/http"

	rainPoetry "github.com/rainbrookx/rain-poetry"
)

func main() {
	subFS, err := fs.Sub(rainPoetry.WebFS, "web")
	if err != nil {
		log.Fatal("静态资源加载失败", err.Error())
		return
	}

	// 添加静态文件
	http.Handle("/", http.FileServerFS(subFS))

	log.Println("listening on 127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
