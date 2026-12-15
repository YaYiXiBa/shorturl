package main

import (
	"fmt"
	"shorturl/configs"
	"shorturl/internal/service"
)

func main() {
	globalConfig := configs.NewGlobalConfig()
	fmt.Printf("Welcome %s \n", globalConfig.ApplicationName)

	hash, err := service.Hash("你")
	if err != nil {
		err = fmt.Errorf("加一层捕获看看 %w\n", err)
		fmt.Printf("%s\n", err)
	}
	fmt.Println(hash)

}
