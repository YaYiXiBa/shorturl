package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"shorturl/internal/handler"
)

func main() {
	//读取环境
	var env string
	flag.StringVar(&env, "env", "dev", "Environment: dev, test, prod")
	flag.Parse()
	fmt.Println("Environment:", env)

	configName := "config" + "-" + env
	viper.SetConfigName(configName)
	viper.SetConfigType("yaml")    // 当没有设置特定的文件后缀名时，必须要指定文件类型
	viper.AddConfigPath("configs") // 在当前文件夹下寻找

	err := viper.ReadInConfig() //读取配置
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Printf("Config file read: %+v \n", viper.AllSettings())
	fmt.Printf("当前连接的MySQL地址: %s \n", viper.GetString("mysql.host"))

	//日志
	logger, _ := zap.NewProduction()

	engine := gin.Default() //创建gin引擎
	handler.RegisterRoutes(
		engine,
		handler.NewUserHandler(logger),
		handler.NewFileHandler(logger),
	) //注册路由
	engine.Run() //开启服务器，默认监听localhost:8080
}
