package service

import "errors"

var (
	ErrNotFound = errors.New("segredo não encontrado")

	ErrInvalid = errors.New("entrada inválida")
)
