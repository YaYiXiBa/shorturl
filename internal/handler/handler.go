package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"shorturl/internal/service"
)

type MyHandler struct {
}

func (h *MyHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {

	res := make(map[string]interface{})

	method := request.Method
	if method == "" {
		res["error"] = "Method is empty"
		fmt.Println("Method is empty")
		WriteResponse(writer, res)
	}
	if method != "POST" {
		res["error"] = "Method is not POST"
		fmt.Println("Method is not POST")
		WriteResponse(writer, res)
	}
	var req struct {
		URL string `json:"url"`
	}

	err := json.NewDecoder(request.Body).Decode(&req)
	if err != nil {
		res["error"] = err.Error()
		WriteResponse(writer, res)
	}

	surl, err := service.ToShortUrl(req.URL)
	if err != nil {
		res["error"] = err.Error()
		WriteResponse(writer, res)
	}

	res["url"] = surl
	WriteResponse(writer, res)
}

func WriteResponse(writer http.ResponseWriter, res map[string]interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(writer)
	encoder.Encode(res)
}
