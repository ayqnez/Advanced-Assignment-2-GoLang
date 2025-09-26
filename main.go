package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

type Animal struct {
	Name string
}

var db *sql.DB

func connectToDB() {
	psqlInfo := fmt.Sprintf("host=localhost port=5432 user=postgres password=12345 dbname=AdvancedDB sslmode=disable")
	var err error
	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	db.SetMaxIdleConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	fmt.Println("Connected to database")
}

func createTable() {
	query :=
		`
			CREATE TABLE animals(
			    id SERIAL PRIMARY KEY,
			    name VARCHAR(255) UNIQUE NOT NULL
			)
		`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	fmt.Println("Table created")
}

func insertAnimalsTx(animals []Animal) {
	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}
	stmt, err := tx.Prepare("INSERT INTO animals(name) VALUES ($1)")
	if err != nil {
		tx.Rollback()
		log.Fatalf("Failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	for _, animal := range animals {
		_, err := stmt.Exec(animal.Name)
		if err != nil {
			tx.Rollback()
			log.Fatalf("Failed to execute statement: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		log.Fatalf("Failed to commit transaction: %v", err)
	}
	fmt.Println("Committed transaction")
}

func queryAnimals(name string, limit, page int) {
	offset := (page - 1) * limit

	rows, err := db.Query(
		"SELECT id, name FROM animals WHERE name=$1 ORDER BY id	LIMIT $2 OFFSET $3", name, limit, offset,
	)
	if err != nil {
		log.Fatalf("Failed to query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			log.Fatalf("Failed to scan: %v", err)
		}
		fmt.Println(id, name)
	}
}

func updateAnimal(id int, name string) {
	_, err := db.Exec("UPDATE animals SET name=$1 WHERE id=$2", name, id)
	if err != nil {
		log.Fatalf("Failed to update: %v", err)
	}
	fmt.Println("Animal updated")
}

func deleteAnimal(id int) {
	_, err := db.Exec("DELETE FROM animals WHERE id=$1", id)
	if err != nil {
		log.Fatalf("Failed to delete: %v", err)
	}
	fmt.Println("Animal deleted")
}

func main() {
	connectToDB()
	//createTable()

	//animals := []Animal{
	//	{Name: "Dog"},
	//	{Name: "Cat"},
	//	{Name: "Bird"},
	//}
	//
	//insertAnimalsTx(animals)
	//queryAnimals("Dog", 1, 1)
	//updateAnimal(1, "Fish")
	deleteAnimal(3)
}
