package handler

import (
	"log"
	"net/http"
)

type FirstHandler struct {
}

func (f *FirstHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	log.Println("触达 FirstHandler")

	log.Println("离开 FirstHandler")
}

func MyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 请求前逻辑
		log.Println("before handler:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r) // 调用下一个处理器
		// 请求后逻辑
		log.Println("after handler")
	})
}
