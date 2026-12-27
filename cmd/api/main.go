package main

import (
	"fmt"
	"net/http"
	"shorturl/internal/handler"
)

func main() {

	mux := http.NewServeMux()
	mux.Handle("/test", &handler.MyHandler{})
	mux.Handle("/midware", handler.MyMiddleware(&handler.FirstHandler{}))
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println(err)
	}
}
