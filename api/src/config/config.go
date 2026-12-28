package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	StringConexaoBanco = ""
	Porta              = 0
)

// Carregar vai ler as variáveis de ambiente e armazenar em config
func Carregar() {
	var erro error

	if erro = godotenv.Load(); erro != nil {
		log.Fatalf("Erro ao ler variáveis de ambiente: %s", erro)
	}

	Porta, erro = strconv.Atoi(os.Getenv("API_PORTA"))
	if erro != nil {
		Porta = 9000	
	}

	StringConexaoBanco = fmt.Sprintf("postgres://%s:%s@/%s?sslmode=disable", os.Getenv("DB_USUARIO"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NOME"))
}