package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() *sql.DB{
	dsn:="root:rootpassword@tcp(127.0.0.1:3306)/golang_chat_db?charset=utf8mb4&parseTime=True&loc=Asia%2FJakarta"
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