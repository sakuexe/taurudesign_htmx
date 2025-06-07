package main

import (
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	var input string
	fmt.Print("Enter text that will be hashed: ")
	fmt.Scanln(&input)

	input = strings.TrimSpace(input)
	hashedResult, err := bcrypt.GenerateFromPassword([]byte(input), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("Error hashing input, error: %s\n", err.Error())
		return
	}

	fmt.Println(string(hashedResult))
}
