package utils

import "errors"

func Password_length_checker(password_length int) (int, error) {
	if password_length >= 10 {
		return 1, errors.New("password length is too long")
	}
	return 0, nil
}
