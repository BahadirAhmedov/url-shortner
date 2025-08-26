package responce

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct{
	Status string `json:"status"` // Error / Ok 
	// omitempty - это параметр который можно указать в стракт тэге json он говорит о том что -
	// если этот параметр будет пустой, то в итоговом джсоне он будет отсутствовать, если же мы -
	// omitempty удалим `json:"error"` то если ошибка будет пустая то в json обекте это поле будет -
	// так же указано просто там будет пустая строчка вместо значения
	Error string `json:"error,omitempty"`	
}

const (
	StatusOK = "OK"
	StatusError = "Error"
)

func OK() Response {
	return Response{
		Status: StatusOK,
	}
}

func Error(msg string) Response {
	return Response{
		Status: StatusError,
		Error: msg,
	}
}
 

func ValidationError(errs validator.ValidationErrors) Response {
	var errMsgs []string

	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("field %s is a required field", err.Field()))
		case "url":
			errMsgs = append(errMsgs, fmt.Sprintf("field %s is not a valid URL", err.Field()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("field %s is not valid", err.Field()))
		}
	}

	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsgs, ", "),
	}
}