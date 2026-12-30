package model

import "testing"

func TestName(t *testing.T) {
	user := &User{Name: "John"}
	user.getName()
}
