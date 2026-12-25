package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	dice := rand.Intn(20) + 1
	fmt.Printf("Выпало: %d\n", dice)

	dsn := fmt.Sprintf("host=localhost port=5432 user=postgres dbname=catsdb sslmode=disable password=%s", os.Getenv("DB_PASSWORD"))
	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Связь есть")

	rollSql := fmt.Sprintf("INSERT INTO rolls (character_name, roll) VALUES ('Mathew', %d)", dice)

	result, err := db.Exec(rollSql)
	if err != nil {
		log.Fatal(err)
	}

	affected, _ := result.RowsAffected()
	fmt.Println("Бросок записан, строк:", affected)

	rows, err := db.Query("SELECT id, name, class, level, hp FROM characters")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name string
		var class string
		var level int
		var hp int

		err = rows.Scan(&id, &name, &class, &level, &hp)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(id, name, class, level, hp)
	}
}
