package main

import (
	"bufio"
	"io"
	"net/http"
	"os"
)

func main() {
	// 启动时从标准输入读取全部内容（只能读一次）
	reader := bufio.NewReader(os.Stdin)
	buffer, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write(buffer) // 所有请求都返回相同的固定内容
	})
	http.ListenAndServe(":8080", nil)
}
