package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/shwet91/student-api/internal/config"
	"github.com/shwet91/student-api/internal/types"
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

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	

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

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var student types.Student


	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
       if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %s", fmt.Sprint(id))
		}

		return types.Student{}, fmt.Errorf("query error : %s", err)
	   }


	   return student, nil

}

func (s *Sqlite) GetStudents() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students")
	if err != nil {
		return nil, err
	}

	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student

		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}

		students = append(students, student)
	}

	return students, nil
}

func (s *Sqlite) UpdateStudent(id int64, feild string, value interface{}) (types.Student, error) {
    //  stmt, err := s.Db.Prepare("UPDATE students SET %s = ? WHERE id = ?", feild)
	 query := fmt.Sprintf("UPDATE students SET %s = ? WHERE id = ?", feild)

	 result, err := s.Db.Exec(query, value, id)
	 if err != nil {
		return types.Student{}, fmt.Errorf("query error : %s", err)
	 }

	 rowsAffeccted, err := result.RowsAffected()
	 if err != nil {
		return types.Student{}, err
	 }

	 if rowsAffeccted == 0 {
        return types.Student{}, fmt.Errorf("No student found with this id : %d", id)
	 }

	 return s.GetStudentById(id)

}

func (s *Sqlite) DeleteStudent(id int64) (error) {

	result, err := s.Db.Exec("DELETE FROM students WHERE id = ?", id)
	if err != nil {
        return fmt.Errorf("delete querry error: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("some error occured : %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no student found with id : %d", id)
	}

	return nil
}