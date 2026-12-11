package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() error {
	connStr := "host=localhost port=5432 user=postgres password=1111 dbname=student_tracker sslmode=disable"

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return err
	}
	if err = db.Ping(); err != nil {
		return err
	}

	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS subjects (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			teacher TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id SERIAL PRIMARY KEY,
			subject_id INTEGER NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			category TEXT NOT NULL,
			deadline DATE NOT NULL,
			status TEXT NOT NULL DEFAULT '-' 
		)`,
		`CREATE TABLE IF NOT EXISTS schedule (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			subject_id INTEGER NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
			day_of_week INTEGER NOT NULL,
			start_time TEXT NOT NULL,
			end_time TEXT NOT NULL,
			room TEXT,
			teacher TEXT,
			week_type INTEGER NOT NULL DEFAULT 0,
			lesson_type TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS grades (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			subject_id INTEGER NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
			control_form TEXT NOT NULL,
			notes TEXT,
			date DATE,
			grade TEXT
		)`,
	}

	for _, q := range queries {
		if _, err = db.Exec(q); err != nil {
			return err
		}
	}
	fmt.Println("База данных готова")
	return nil
}
