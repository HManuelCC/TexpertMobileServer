package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func connectToMySQL() (*sql.DB, error) {
	dsn := dsnFromEnv()

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
	// Lógica de conexión a MySQL
}

func dsnFromEnv() string {
	loadEnv()

	// Lógica para construir el DSN desde variables de entorno
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USERNAME")
	pass := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_DATABASE")
	//charset := os.Getenv("DB_CHARSET")

	//maxOpen, _ := strconv.Atoi(os.Getenv("DB_MAX_OPEN_CONNS"))
	//maxIdle, _ := strconv.Atoi(os.Getenv("DB_MAX_IDLE_CONNS"))
	//maxLifetimeStr := os.Getenv("DB_CONN_MAX_LIFETIME")
	//maxLifetime, _ := time.ParseDuration(maxLifetimeStr)

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s",
		user,
		pass,
		host,
		port,
		dbname,
	)
	return dsn
}

func loadEnv() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("No .env file found, relying on environment variables")
	}
}
