package storage

import "errors"

// Общие ошибки для storage
var (
	ErrURLNotFound = errors.New("url not found")
	ErrURLExists = errors.New("url exists")
)