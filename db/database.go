package db

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Dwarf struct {
	Original string
	Short    string
}

func init() {
	con, err := sql.Open("sqlite3", "./data.db")

	if err != nil {
		log.Panic(err)
	}

	db = con

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS dwarfs (
		original TEXT unique,
		short TEXT unique
	)`)

	if err != nil {
		log.Panic("Dwarfs table error ", err)
	}

	log.Print("Database OK")
}

func Ping() {
	start := time.Now()
	err := db.Ping()
	if err != nil {
		log.Panic("The ping failed, DB doesn't work", err)
	}
	elapsed := time.Since(start)
	log.Printf("Ping correctly: %d ms", elapsed.Milliseconds())
}

func Get(value string) (Dwarf, error) {
	dwarf := Dwarf{}
	column := "short"

	if strings.HasPrefix(value, "http") {
		column = "original"
	}

	row := db.QueryRow(fmt.Sprintf("SELECT * FROM dwarfs WHERE %s = ?", column), value)
	err := row.Scan(&dwarf.Original, &dwarf.Short)

	if err != nil {
		if err == sql.ErrNoRows {
			return dwarf, errors.New("Not found")
		}
		return dwarf, err
	}

	return dwarf, nil
}

func Insert(dwarf Dwarf) error {
	log.Println("Url added ", dwarf)
	_, err := db.Exec("INSERT INTO dwarfs (original, short) VALUES (?,?)", dwarf.Original, dwarf.Short)
	return err
}
