package database

import (
	"database/sql"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() *sql.DB{
	dsn:=os.Getenv("DSN")
	db,err:= sql.Open("mysql",dsn)
	if err!=nil {
		slog.Error("Gagal membuka database, DSN salah", "error", err)
		os.Exit(1)
	}

	db.SetMaxOpenConns(100) //seberapa banyak yang boleh nyambung bersamaan
	db.SetMaxIdleConns(10) //seberapa kursi yang disiapin langsung
	db.SetConnMaxLifetime(5 * time.Minute) //seberapaa lama koneksi boleh nyambung, seblum diancurin
	db.SetConnMaxIdleTime(1 * time.Minute) //seberapa kama koneksi boleh nganggur
	
	err= db.Ping()
	if err!=nil {
		slog.Error("Gagal koneksi (Ping) ke database MySQL", "error", err)
		os.Exit(1)
	}
	slog.Info("Koneksi ke database MySQL berhasil")	
	return db
}