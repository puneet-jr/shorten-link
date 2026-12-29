package link

import (
	"fmt"
	"errors"
)

var (
	ErrNotFound	=	erros.New("link not found")
	ErrExpired	=	errors.New("link expired")
	ErrCodeTaken	=	errors.New("link is already taken")
)

type ValidationError string {
	Field	string
	Message string
}

// the Error() is a builtin funciton in golang so that we use - errors.Is, errors.At() etc
// While checing errors
func(e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
