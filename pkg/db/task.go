package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func GetTask(id int) (*Task, error) {
	var t Task
	var repeat sql.NullString
	var dbID int
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	row := DB.QueryRow(query, id)
	err := row.Scan(&dbID, &t.Date, &t.Title, &t.Comment, &repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	t.ID = strconv.Itoa(dbID)
	if repeat.Valid {
		t.Repeat = repeat.String
	}
	return &t, nil
}

func UpdateTask(id int, task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("задача с id %d не найдена", id)
	}
	return nil
}

func Tasks(limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?`
	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)
	for rows.Next() {
		t := &Task{}
		var repeat sql.NullString
		var dbID int
		err := rows.Scan(&dbID, &t.Date, &t.Title, &t.Comment, &repeat)
		if err != nil {
			return nil, err
		}
		t.ID = strconv.Itoa(dbID)
		if repeat.Valid {
			t.Repeat = repeat.String
		}
		tasks = append(tasks, t)
	}
	// проверка ошибок итерации
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func DeleteTask(id int) error {
	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := DB.Exec(query, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("задача с id %d не найдена", id)
	}
	return nil
}

func UpdateTaskDate(id int, newDate string) error {
	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := DB.Exec(query, newDate, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("задача с id %d не найдена", id)
	}
	return nil
}
