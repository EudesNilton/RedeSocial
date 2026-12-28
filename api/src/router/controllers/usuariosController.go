package controllers

import (
	"net/http"
)

// CriarUsuario é a função responsável por criar um usuário
func CriarUsuario(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Usuário criado com sucesso"))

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

