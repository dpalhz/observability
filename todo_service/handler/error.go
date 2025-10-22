package handler

import "errors"

var (
	ErrNoRoute    = errors.New("no route")
	ErrInvalidURI = errors.New("invalid URI")
)
