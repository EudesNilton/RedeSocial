package models

import (
	"errors"
	"strings"
	"time"
)

// Usuario representa um usuário que irá utilizar a rede social
type Usuario struct {
	ID       uint64    `json:"id,omitempty"`
	Nome     string    `json:"nome,omitempty"`
	Nick     string    `json:"nick,omitempty"`
	Email    string    `json:"email,omitempty"`
	Senha    string    `json:"senha,omitempty"`
	CriadoEm time.Time `json:"criadoEm,omitempty"`
}

func (usuario *Usuario) Preparar() error {
	if erro := usuario.validar(); erro != nil {
		return erro
	}

	usuario.formatar()
	return nil
}

func (usuario *Usuario) validar() error{
	if usuario.Nome == "" {
		return errors.New("o nome do usuário é obrigatório")
	}
	if usuario.Nick == "" {
		return errors.New("o nick do usuário é obrigatório")
	}
	if usuario.Email == "" {
		return errors.New("o email do usuário é obrigatório")
	}
	if usuario.Senha == "" {
		return errors.New("a senha do usuário é obrigatória")
	}
	return nil
}

func (usuario *Usuario) formatar() {
	usuario.Nome = strings.TrimSpace(usuario.Nome)
	usuario.Nick = strings.TrimSpace(usuario.Nick)
	usuario.Email = strings.TrimSpace(usuario.Email)
}