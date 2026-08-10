package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() *sql.DB{
	dsn:=os.Getenv("DSN")
	db,err:= sql.Open("mysql",dsn)
	if err!=nil {
		log.Fatalf("Gagal membuka database, dsn salah: %v",err)
	}

	db.SetMaxOpenConns(100) //seberapa banyak yang boleh nyambung bersamaan
	db.SetMaxIdleConns(10) //seberapa kursi yang disiapin langsung
	db.SetConnMaxLifetime(5 * time.Minute) //seberapaa lama koneksi boleh nyambung, seblum diancurin
	db.SetConnMaxIdleTime(1 * time.Minute) //seberapa kama koneksi boleh nganggur
	
	err= db.Ping()
	if err!=nil {
		log.Fatalf("Gagal koneksi ke database: %v",err)
	}
	fmt.Print("Koneksi ke database mysql berhasil")
	return db
}