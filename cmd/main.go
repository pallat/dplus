package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	body := bytes.NewBufferString(`{
		"name":"Go",
		"imageUrl":"http://go.png"
		}`)
	resp, err := http.Post("http://localhost:9999/languages", "application/json", body)
	if err != nil {
		log.Fatal(err)
	}

	if resp.StatusCode == http.StatusInternalServerError {

	}
	if resp.StatusCode == http.StatusBadRequest {
	}

	defer resp.Body.Close()

	var lang map[string]any

	if err := json.NewDecoder(resp.Body).Decode(&lang); err != nil {
		log.Fatal(err)
	}

	fmt.Println(lang)
}

func mainDB() {
	db, err := sql.Open("mysql", "root:my-secret-pw@/mydb")
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}

	stmt := `CREATE TABLE laguages (
    id INT primary key auto_increment,
    name VARCHAR(255),
    imageUrl VARCHAR(255),
    created_at VARCHAR(255),
    updated_at VARCHAR(255),
    deleted_at VARCHAR(255)
);`

	ctx1, cancel1 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel1()
	if _, err := db.ExecContext(ctx1, stmt); err != nil {
		log.Fatal(err)
	}
}

func newCounter() func() int {
	n := 0
	return func() int {
		defer func() { n++ }()
		return n
	}
}

func lastMessage() {
	fmt.Println("bye")
}
