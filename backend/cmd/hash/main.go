package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	h, err := bcrypt.GenerateFromPassword([]byte("admin7Blur"), 10)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(h))
}
