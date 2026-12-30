package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestEncode(t *testing.T) {
	encode := Encode(8278378)
	fmt.Println(encode)
}

func TestDecode(t *testing.T) {
	decode, err := Decode("uyd87")
	if err != nil {
		if errors.Is(err, ErrInvalidCharacter) {
			t.Errorf("Decode error: %v", err)
		}
		if errors.Is(err, ErrOverflow) {
			t.Errorf("Decode error: %v", err)
		}
	}
	fmt.Println(decode)
}

func TestHttpGet(t *testing.T) {
	resp, err := http.Get("https://baidu.com")
	if err != nil {
		fmt.Println(err)
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(resp.Body)
	fmt.Println(string(content))
}

type Person struct {
	UserId   string
	Username string
	Age      int
	Address  string
}

func TestHttpPost(t *testing.T) {
	person := Person{
		UserId:   "120",
		Username: "jack",
		Age:      18,
		Address:  "usa",
	}
	json, _ := json.Marshal(person)
	reader := bytes.NewReader(json)
	resp, err := http.Post("https://golang.org", "application/json;charset=utf-8", reader)
	if err != nil {
		fmt.Println(err)
	}
	defer resp.Body.Close()
	all, err := io.ReadAll(resp.Body)
	fmt.Printf("post收到响应:%s", string(all))

}

func TestToShortUrl(t *testing.T) {
	url, err := ToShortUrl("https://golang.xiniushu.com/%E8%AF%AD%E8%A8%80%E5%85%A5%E9%97%A8/%E8%AF%AD%E6%B3%95%E8%BF%9B%E9%98%B6/95.error.html#%E5%A4%84%E7%90%86")
	if err != nil {
		fmt.Printf("报错%s", err)
	}
	fmt.Printf("短链结果:%s", url)
}
