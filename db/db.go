// Package db implementa a conexão com o banco de dados
package db

import (
	"database/sql"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func ConectaComBancoDeDados() *sql.DB {
	err := godotenv.Load()
	if err != nil {
		panic(err.Error())
	}

	dbURL := os.Getenv("DATABASE_URL")

	conexao := dbURL
	db, err := sql.Open("postgres", conexao)
	if err != nil {
		panic(err.Error())
	}

	return db
}
