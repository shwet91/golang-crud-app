package sqlite

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
	"github.com/shwet91/student-api/internal/config"
	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}


func New(cfg *config.Config) (*Sqlite, error){

	db, err := sql.Open("sqlite", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil 
}

func (s Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	

	stmt, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	resut, err := stmt.Exec(name, email, age)
	if err != nil {
           return 0, err
	}

	lastId, err := resut.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId, nil
	
	
	// return 0, nil 
}