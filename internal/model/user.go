package model

type User struct {
	Name string `json:"name" form:"name"`
	Age  int    `json:"age" form:"age"`
}

func (u *User) getName() string {
	return u.Name
}

func (u *User) getAge() int {
	return u.Age
}
