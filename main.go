package main

import (
	"fmt"
	"os"

	"flag"

	"github.com/Ghernandez1991/go_tracker/utils"
	"github.com/eiannone/keyboard"
)

func main() {
	//GOOS=darwin GOARCH=arm64 go build -o myapp-arm64

	inputPtr := flag.String("secret_password", "default_val", "The string item to process")

	flag.Parse()
	fmt.Printf("secret_password: %s\n", *inputPtr)

	password_length := len(*inputPtr)
	fmt.Println("Length:", password_length)

	exit_code, error := utils.Password_length_checker(password_length)
	if error != nil {
		fmt.Println("Password is too long")
		fmt.Println("exit code is:", exit_code)

		os.Exit(1)
	}

	if err := keyboard.Open(); err != nil {
		panic(err)
	}
	defer func() {
		_ = keyboard.Close()
	}()

	fmt.Println("Press ESC to quit")
	last_ten_letters := []rune{}
	counter := 0
	for {
		char, key, err := keyboard.GetKey()
		if err != nil {
			panic(err)
		}
		fmt.Printf("You pressed: rune %q, key %X\r\n", char, key)

		if key == keyboard.KeyEsc {
			break

		}
		last_ten_letters = append(last_ten_letters, char)
		counter += 1
		for _, r := range last_ten_letters {
			fmt.Printf("%c ", r)
		}
		fmt.Printf("You have pressed %d number of characters", counter)
	}
}
