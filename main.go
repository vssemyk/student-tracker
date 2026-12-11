package main

import (
	"fmt"
	"net/http"
)

func main() {
	if err := initDB(); err != nil {
		fmt.Println("Ошибка БД:", err)
		return
	}

	// Аутентификация
	http.HandleFunc("/login", loginPage)
	http.HandleFunc("/register", registerPage)
	http.HandleFunc("/logout", logoutHandler)

	// Основные страницы
	http.HandleFunc("/", tasksPage)
	http.HandleFunc("/about", aboutPage)
	http.HandleFunc("/subjects", subjectsPage)
	http.HandleFunc("/subjects/add", addSubjectHandler)
	http.HandleFunc("/subjects/edit", editSubjectHandler)
	http.HandleFunc("/subjects/delete", deleteSubjectHandler)
	http.HandleFunc("/subjects/view", viewSubjectPage)
	http.HandleFunc("/tasks/add", addTaskHandler)
	http.HandleFunc("/tasks/status", updateTaskStatusHandler)
	http.HandleFunc("/tasks/delete", deleteTaskHandler)
	http.HandleFunc("/schedule", schedulePage)
	http.HandleFunc("/schedule/add", addScheduleHandler)
	http.HandleFunc("/schedule/delete", deleteScheduleHandler)
	http.HandleFunc("/tasks/edit", editTaskHandler)
	http.HandleFunc("/schedule/edit", editScheduleHandler)
	http.HandleFunc("/grades", gradesPage)
	http.HandleFunc("/grades/add", addGradeHandler)
	http.HandleFunc("/grades/edit", editGradeHandler)
	http.HandleFunc("/grades/delete", deleteGradeHandler)

	// Статика
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
