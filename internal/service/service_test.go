package service

import (
	"fmt"
	"net/http"
	"testing"
)

func TestEncode(t *testing.T) {
	encode := Encode(8278378)
	fmt.Println(encode)
}

func TestDecode(t *testing.T) {
	decode, err := Decode("YjaE")
	if err != nil {
		fmt.Printf("报错信息：%s", err)
	}
	fmt.Println(decode)
}

func TestHttpGet(t *testing.T) {
	resp, err := http.Get("https://baidu.com")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("得到相应:%#v \n", resp)
	fmt.Printf("得到相应:%+v \n", resp)
	fmt.Printf("得到相应:%v \n", resp)
}
