package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := "Shafafrin@030526"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 14)
	fmt.Println(string(hash))
}
