package service

import "fmt"

func SayNameAge(name string, age int) string {
	return fmt.Sprintf("名字是:%s，年龄是:%d\n", name, age)
}
