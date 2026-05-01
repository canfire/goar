package auth

import "errors"

type LoginWay uint8

const (
	LoginWayUnknown LoginWay = 0
	LoginWayEmail   LoginWay = 1
	LoginWayPhone   LoginWay = 2
)

var (
	ErrInvalidLoginWay = errors.New("invalid login way")
)