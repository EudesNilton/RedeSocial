package repositorios

import (
	"api/src/models"
	"database/sql"
)

type Usuarios struct {
	db *sql.DB
}

// NovoRepositorioDeUsuarios cria um repositório de usuários
func NovoRepositorioDeUsuarios(db *sql.DB) *Usuarios {
	return &Usuarios{db}
}

func (u Usuarios) Criar(usuario models.Usuario) (uint64, error) {
	statement, erro := u.db.Prepare("insert into usuarios (nome, nick, email, senha) values ($1, $2, $3, $4) returning id")
	if erro != nil {
		return 0, erro
	}
	defer statement.Close()

	var ultimoIDInserido uint64
	erro = statement.QueryRow(usuario.Nome, usuario.Nick, usuario.Email, usuario.Senha).Scan(&ultimoIDInserido)
	if erro != nil {
		return 0, erro
	}

	return ultimoIDInserido, nil
}
