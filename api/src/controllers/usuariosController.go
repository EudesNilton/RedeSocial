package controllers

import (
	database "api/src/banco"
	"api/src/models"
	repositorios "api/src/ropositorios"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

// CriarUsuario é a função responsável por criar um usuário
func CriarUsuario(w http.ResponseWriter, r *http.Request) {
	corpoRequest, erro := io.ReadAll(r.Body)
	if erro != nil {
		log.Fatal(erro)
		return
	}

	var usuario models.Usuario
	if erro = json.Unmarshal(corpoRequest, &usuario); erro != nil {
		log.Fatal(erro)
	}

	db, erro := database.Conectar()
	if erro != nil {
		log.Fatal(erro)
	}

	repositorio := repositorios.NovoRepositorioDeUsuarios(db)
	repositorio.Criar(usuario)
}

// BuscarUsuarios é a função responsável por buscar todos os usuários
func BuscarUsuarios(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Usuários encontrados com sucesso"))

}

// BuscarUsuario é a função responsável por buscar um usuário específico
func BuscarUsuario(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Usuário encontrado com sucesso"))

}

// AtualizarUsuario é a função responsável por atualizar um usuário específico
func AtualizarUsuario(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Usuário atualizado com sucesso"))

}

// DeletarUsuario é a função responsável por deletar um usuário específico
func DeletarUsuario(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Usuário deletado com sucesso"))

}

