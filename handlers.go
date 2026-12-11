package main

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strings"
	"time"
)

func hashPassword(p string) string {
	h := sha256.Sum256([]byte(p))
	return fmt.Sprintf("%x", h)
}

func currentUserID(r *http.Request) int {
	cookie, err := r.Cookie("user_id")
	if err != nil {
		return 0
	}
	var id int
	fmt.Sscanf(cookie.Value, "%d", &id)
	return id
}

func requireAuth(w http.ResponseWriter, r *http.Request) bool {
	if currentUserID(r) == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return false
	}
	return true
}

func categoryName(c string) string {
	switch c {
	case "lab":
		return "Лабораторная"
	case "practice":
		return "Практика"
	case "lecture":
		return "Лекция"
	case "other":
		return "Другое"
	}

	return c
}

func render(w http.ResponseWriter, page string, data map[string]interface{}) {
	files := []string{"templates/layout.html", "templates/" + page}
	tmpl, err := template.New("layout.html").Funcs(template.FuncMap{
		"categoryName": categoryName,
	}).ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.ExecuteTemplate(w, "layout.html", data)
}

func renderAuth(w http.ResponseWriter, page string, data map[string]interface{}) {
	tmpl, err := template.ParseFiles("templates/layout_auth.html", "templates/"+page)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.ExecuteTemplate(w, "layout_auth.html", data)
}

func getSubjects(userID int) []Subject {
	rows, err := db.Query("SELECT id, name, teacher FROM subjects WHERE user_id=$1 ORDER BY name", userID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	subjects := []Subject{}
	for rows.Next() {
		var s Subject
		var teacher sql.NullString
		rows.Scan(&s.ID, &s.Name, &teacher)
		if teacher.Valid {
			s.Teacher = teacher.String
		}
		subjects = append(subjects, s)
	}
	return subjects
}

// Авторизация

func registerPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		if username == "" || password == "" {
			http.Redirect(w, r, "/register?error=empty", http.StatusSeeOther)
			return
		}

		_, err := db.Exec("INSERT INTO users (username, password) VALUES ($1, $2)",
			username, hashPassword(password))
		if err != nil {
			http.Redirect(w, r, "/register?error=exists", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Title": "Регистрация",
	}
	if r.URL.Query().Get("error") == "exists" {
		data["Error"] = "Такой логин уже существует"
	} else if r.URL.Query().Get("error") == "empty" {
		data["Error"] = "Заполните все поля"
	}
	renderAuth(w, "register.html", data)
}

func loginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		var id int
		err := db.QueryRow("SELECT id FROM users WHERE username=$1 AND password=$2",
			username, hashPassword(password)).Scan(&id)
		if err != nil {
			http.Redirect(w, r, "/login?error=1", http.StatusSeeOther)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:  "user_id",
			Value: fmt.Sprint(id),
			Path:  "/",
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Title": "Вход",
	}
	if r.URL.Query().Get("error") != "" {
		data["Error"] = "Неверный логин или пароль"
	}
	renderAuth(w, "login.html", data)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "user_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Список задач с фильтрами

func tasksPage(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	subjects := getSubjects(userID)

	subjectFilter := 0
	fmt.Sscanf(r.URL.Query().Get("subject"), "%d", &subjectFilter)
	categoryFilter := r.URL.Query().Get("category")
	statusFilter := r.URL.Query().Get("status")

	sortCol := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	if order != "desc" {
		order = "asc"
	}

	var orderBy string
	switch sortCol {
	case "subject":
		orderBy = "s.name " + order
	case "title":
		orderBy = "t.title " + order
	case "category":
		orderBy = "t.category " + order
	case "status":
		orderBy = "t.status " + order
	case "deadline":
		orderBy = "t.deadline " + order
	default:
		orderBy = "t.deadline asc"
	}

	query := `SELECT t.id, t.subject_id, t.title, t.category,
	                 TO_CHAR(t.deadline, 'DD.MM.YY'), TO_CHAR(t.deadline, 'YYYY-MM-DD'), t.status, s.name
	          FROM tasks t
	          JOIN subjects s ON s.id = t.subject_id
	          WHERE s.user_id = $1`
	args := []interface{}{userID}
	n := 2

	if subjectFilter > 0 {
		query += fmt.Sprintf(" AND t.subject_id = $%d", n)
		args = append(args, subjectFilter)
		n++
	}
	if categoryFilter != "" {
		query += fmt.Sprintf(" AND t.category = $%d", n)
		args = append(args, categoryFilter)
		n++
	}
	if statusFilter != "" {
		query += fmt.Sprintf(" AND t.status = $%d", n)
		args = append(args, statusFilter)
		n++
	}
	query += " ORDER BY " + orderBy

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var t Task
		rows.Scan(&t.ID, &t.SubjectID, &t.Title, &t.Category, &t.Deadline, &t.DeadlineRaw, &t.Status, &t.SubjectName)

		dTime, _ := time.ParseInLocation("2006-01-02", t.DeadlineRaw, time.Local)
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

		if dTime.Before(today) || dTime.Equal(today) {
			t.DeadlineClass = "deadline-overdue"
		} else if dTime.Sub(today).Hours() < 72 {
			t.DeadlineClass = "deadline-soon"
		}
		tasks = append(tasks, t)
	}

	render(w, "tasks.html", map[string]interface{}{
		"Title": "Все задачи", "Tasks": tasks, "Subjects": subjects,
		"SubjectFilter": subjectFilter, "CategoryFilter": categoryFilter,
		"StatusFilter": statusFilter, "CurrentSort": sortCol, "CurrentOrder": order,
	})
}

// Предметы

func subjectsPage(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	subjects := getSubjects(userID)

	openID := 0
	fmt.Sscanf(r.URL.Query().Get("open_id"), "%d", &openID)

	for i := range subjects {
		var total, done int
		db.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'passed') 
		             FROM tasks WHERE subject_id=$1`, subjects[i].ID).Scan(&total, &done)
		subjects[i].TotalTasks = total
		subjects[i].DoneTasks = done

		rows, _ := db.Query(`SELECT id, title, category, TO_CHAR(deadline, 'DD.MM'), status 
		                     FROM tasks WHERE subject_id=$1 ORDER BY deadline`, subjects[i].ID)
		var tasks []Task
		for rows.Next() {
			var t Task
			rows.Scan(&t.ID, &t.Title, &t.Category, &t.Deadline, &t.Status)
			tasks = append(tasks, t)
		}
		rows.Close()
		subjects[i].Tasks = tasks
	}

	render(w, "subjects.html", map[string]interface{}{
		"Title":    "Предметы",
		"Subjects": subjects,
		"OpenID":   openID,
	})
}

func addSubjectHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/subjects", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)
	name := r.FormValue("name")
	if name != "" {
		db.Exec("INSERT INTO subjects (user_id, name) VALUES ($1, $2)", userID, name)
	}
	http.Redirect(w, r, "/subjects", http.StatusSeeOther)
}

func deleteSubjectHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/subjects", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")
	db.Exec("DELETE FROM subjects WHERE id=$1 AND user_id=$2", id, userID)
	http.Redirect(w, r, "/subjects", http.StatusSeeOther)
}

func viewSubjectPage(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	subjectID := r.URL.Query().Get("id")
	if subjectID == "" {
		http.Redirect(w, r, "/subjects", http.StatusSeeOther)
		return
	}

	var subject Subject
	var teacher sql.NullString
	err := db.QueryRow("SELECT id, name, teacher FROM subjects WHERE id=$1 AND user_id=$2", subjectID, userID).Scan(&subject.ID, &subject.Name, &teacher)
	if err != nil {
		http.Error(w, "Предмет не найден", 404)
		return
	}
	if teacher.Valid {
		subject.Teacher = teacher.String
	}

	rows, _ := db.Query(`SELECT id, title, category, TO_CHAR(deadline, 'DD.MM.YY'), TO_CHAR(deadline, 'YYYY-MM-DD'), status
	                     FROM tasks WHERE subject_id=$1 ORDER BY deadline`, subjectID)
	tasks := []Task{}
	for rows.Next() {
		var t Task
		rows.Scan(&t.ID, &t.Title, &t.Category, &t.Deadline, &t.DeadlineRaw, &t.Status)
		tasks = append(tasks, t)
	}
	rows.Close()

	render(w, "subject_view.html", map[string]interface{}{"Title": subject.Name, "Subject": subject, "Tasks": tasks})
}

// Задачи

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	back := r.FormValue("back")
	if back == "" {
		back = "/"
	}
	if r.Method != "POST" {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	subjectID := r.FormValue("subject_id")
	title := r.FormValue("title")
	category := r.FormValue("category")
	deadline := r.FormValue("deadline")
	if subjectID != "" && title != "" && deadline != "" {
		db.Exec(`INSERT INTO tasks (subject_id, title, category, deadline)
		         VALUES ($1, $2, $3, $4)`, subjectID, title, category, deadline)
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}
func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")
	title := r.FormValue("title")
	category := r.FormValue("category")
	deadline := r.FormValue("deadline")
	status := r.FormValue("status")
	back := r.FormValue("back")
	if back == "" {
		back = "/"
	}

	db.Exec(`UPDATE tasks SET title=$1, category=$2, deadline=$3, status=$4 
	         WHERE id=$5 AND subject_id IN (SELECT id FROM subjects WHERE user_id=$6)`,
		title, category, deadline, status, id, userID)
	http.Redirect(w, r, back, http.StatusSeeOther)
}

func updateTaskStatusHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")
	status := r.FormValue("status")
	back := r.FormValue("back")
	if back == "" {
		back = "/"
	}
	db.Exec(`UPDATE tasks SET status=$1 
	         WHERE id=$2 AND subject_id IN (SELECT id FROM subjects WHERE user_id=$3)`,
		status, id, userID)
	http.Redirect(w, r, back, http.StatusSeeOther)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")
	back := r.FormValue("back")
	if back == "" {
		back = "/"
	}
	db.Exec(`DELETE FROM tasks
	         WHERE id=$1 AND subject_id IN (SELECT id FROM subjects WHERE user_id=$2)`,
		id, userID)
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// Расписание
type TimeSlot struct {
	StartTime string
	EndTime   string
	Odd       []Schedule
	Even      []Schedule
}

func schedulePage(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	subjects := getSubjects(userID)

	viewMode := r.URL.Query().Get("view")
	if viewMode == "" {
		viewMode = "all"
	}

	rows, _ := db.Query(`SELECT sc.id, sc.day_of_week, sc.start_time, sc.end_time, sc.room, sc.teacher, sc.week_type, sc.lesson_type, s.name
	                     FROM schedule sc JOIN subjects s ON s.id = sc.subject_id
	                     WHERE sc.user_id=$1 ORDER BY sc.day_of_week, sc.start_time`, userID)

	daySlotMap := make(map[int]map[string][]Schedule)
	for rows.Next() {
		var s Schedule
		var teacher, room, lType sql.NullString
		rows.Scan(&s.ID, &s.DayOfWeek, &s.StartTime, &s.EndTime, &room, &teacher, &s.WeekType, &lType, &s.SubjectName)
		s.Room = room.String
		s.Teacher = teacher.String
		s.LessonType = lType.String

		timeKey := s.StartTime + " - " + s.EndTime
		if daySlotMap[s.DayOfWeek] == nil {
			daySlotMap[s.DayOfWeek] = make(map[string][]Schedule)
		}
		daySlotMap[s.DayOfWeek][timeKey] = append(daySlotMap[s.DayOfWeek][timeKey], s)
	}
	rows.Close()

	daySlots := make(map[int][]TimeSlot)
	for day, slotsMap := range daySlotMap {
		var times []string
		for t := range slotsMap {
			times = append(times, t)
		}
		sort.Strings(times)

		var slots []TimeSlot
		for _, t := range times {
			parts := strings.Split(t, " - ")
			slot := TimeSlot{StartTime: parts[0], EndTime: parts[1]}

			for _, s := range slotsMap[t] {
				if s.WeekType == 1 || s.WeekType == 0 {
					slot.Odd = append(slot.Odd, s)
				}
				if s.WeekType == 2 || s.WeekType == 0 {
					slot.Even = append(slot.Even, s)
				}
			}
			slots = append(slots, slot)
		}
		daySlots[day] = slots
	}

	render(w, "schedule.html", map[string]interface{}{
		"Title": "Расписание", "Subjects": subjects, "DaySlots": daySlots,
		"Days":     []string{"", "Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота", "Воскресенье"},
		"ViewMode": viewMode,
	})
}

func addScheduleHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/schedule", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)

	subjectName := r.FormValue("subject_name")
	if subjectName == "" {
		http.Redirect(w, r, "/schedule", http.StatusSeeOther)
		return
	}

	var subjectID int
	err := db.QueryRow("SELECT id FROM subjects WHERE name=$1 AND user_id=$2", subjectName, userID).Scan(&subjectID)
	if err == sql.ErrNoRows {
		db.QueryRow("INSERT INTO subjects (user_id, name) VALUES ($1, $2) RETURNING id", userID, subjectName).Scan(&subjectID)
	}

	db.Exec(`INSERT INTO schedule (user_id, subject_id, day_of_week, start_time, end_time, room, teacher, week_type, lesson_type)
	         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		userID, subjectID, r.FormValue("day_of_week"),
		r.FormValue("start_time"), r.FormValue("end_time"), r.FormValue("room"),
		r.FormValue("teacher"), r.FormValue("week_type"), r.FormValue("lesson_type"))
	http.Redirect(w, r, "/schedule", http.StatusSeeOther)
}

func deleteScheduleHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	db.Exec("DELETE FROM schedule WHERE id=$1 AND user_id=$2", r.FormValue("id"), userID)
	http.Redirect(w, r, "/schedule", http.StatusSeeOther)
}

func editScheduleHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/schedule", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")
	subjectName := r.FormValue("subject_name")

	var subjectID int
	db.QueryRow("SELECT subject_id FROM schedule WHERE id=$1 AND user_id=$2", id, userID).Scan(&subjectID)

	if subjectName != "" {
		var checkID int
		err := db.QueryRow("SELECT id FROM subjects WHERE name=$1 AND user_id=$2", subjectName, userID).Scan(&checkID)
		if err == sql.ErrNoRows {
			db.QueryRow("INSERT INTO subjects (user_id, name) VALUES ($1, $2) RETURNING id", userID, subjectName).Scan(&checkID)
		}
		subjectID = checkID
	}

	db.Exec(`UPDATE schedule SET 
	            subject_id=$1, day_of_week=$2, start_time=$3, end_time=$4, 
	            room=$5, teacher=$6, week_type=$7, lesson_type=$8
	         WHERE id=$9 AND user_id=$10`,
		subjectID, r.FormValue("day_of_week"), r.FormValue("start_time"), r.FormValue("end_time"),
		r.FormValue("room"), r.FormValue("teacher"), r.FormValue("week_type"),
		r.FormValue("lesson_type"), id, userID)

	http.Redirect(w, r, "/schedule?view="+r.FormValue("back_view"), http.StatusSeeOther)
}

func editSubjectHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/subjects", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")
	name := r.FormValue("name")

	if name != "" {
		db.Exec("UPDATE subjects SET name=$1 WHERE id=$2 AND user_id=$3", name, id, userID)
	}
	http.Redirect(w, r, "/subjects/view?id="+id, http.StatusSeeOther)
}

// Успеваемость
func gradesPage(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	subjects := getSubjects(userID)

	rows, _ := db.Query(`SELECT g.id, g.subject_id, s.name, g.control_form, g.notes, 
	                            TO_CHAR(g.date, 'DD.MM.YYYY'), TO_CHAR(g.date, 'YYYY-MM-DD'), g.grade
	                     FROM grades g JOIN subjects s ON s.id = g.subject_id
	                     WHERE g.user_id=$1 ORDER BY g.date DESC`, userID)

	grades := []Grade{}
	for rows.Next() {
		var g Grade
		var notes, date, dateRaw, grade sql.NullString
		rows.Scan(&g.ID, &g.SubjectID, &g.SubjectName, &g.ControlForm, &notes, &date, &dateRaw, &grade)
		g.Notes = notes.String
		g.Date = date.String
		g.DateRaw = dateRaw.String
		g.Grade = grade.String

		db.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'passed') 
		             FROM tasks WHERE subject_id=$1`, g.SubjectID).Scan(&g.TotalTasks, &g.DoneTasks)
		grades = append(grades, g)
	}
	rows.Close()

	render(w, "grades.html", map[string]interface{}{
		"Title": "Успеваемость", "Grades": grades, "Subjects": subjects,
	})
}

func addGradeHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Redirect(w, r, "/grades", http.StatusSeeOther)
		return
	}
	userID := currentUserID(r)

	subjectName := r.FormValue("subject_name")
	if subjectName == "" {
		http.Redirect(w, r, "/grades", http.StatusSeeOther)
		return
	}

	var subjectID int
	err := db.QueryRow("SELECT id FROM subjects WHERE name=$1 AND user_id=$2", subjectName, userID).Scan(&subjectID)
	if err == sql.ErrNoRows {
		db.QueryRow("INSERT INTO subjects (user_id, name) VALUES ($1, $2) RETURNING id", userID, subjectName).Scan(&subjectID)
	}

	var dateVal interface{}
	if d := r.FormValue("date"); d != "" {
		dateVal = d
	} else {
		dateVal = nil
	}

	db.Exec(`INSERT INTO grades (user_id, subject_id, control_form, notes, date, grade)
	         VALUES ($1, $2, $3, $4, $5, $6)`,
		userID, subjectID, r.FormValue("control_form"),
		r.FormValue("notes"), dateVal, r.FormValue("grade"))
	http.Redirect(w, r, "/grades", http.StatusSeeOther)
}

func editGradeHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	id := r.FormValue("id")

	var dateVal interface{}
	if d := r.FormValue("date"); d != "" {
		dateVal = d
	} else {
		dateVal = nil
	}

	subjectName := r.FormValue("subject_name")
	var subjectID int
	if subjectName != "" {
		err := db.QueryRow("SELECT id FROM subjects WHERE name=$1 AND user_id=$2", subjectName, userID).Scan(&subjectID)
		if err == sql.ErrNoRows {
			db.QueryRow("INSERT INTO subjects (user_id, name) VALUES ($1, $2) RETURNING id", userID, subjectName).Scan(&subjectID)
		}
	} else {
		db.QueryRow("SELECT subject_id FROM grades WHERE id=$1 AND user_id=$2", id, userID).Scan(&subjectID)
	}

	db.Exec(`UPDATE grades SET subject_id=$1, control_form=$2, grade=$3, notes=$4, date=$5 
	         WHERE id=$6 AND user_id=$7`,
		subjectID, r.FormValue("control_form"), r.FormValue("grade"), r.FormValue("notes"), dateVal,
		id, userID)
	http.Redirect(w, r, "/grades", http.StatusSeeOther)
}

func deleteGradeHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	userID := currentUserID(r)
	db.Exec(`DELETE FROM grades WHERE id=$1 AND user_id=$2`, r.FormValue("id"), userID)
	http.Redirect(w, r, "/grades", http.StatusSeeOther)
}

// FAQ

func aboutPage(w http.ResponseWriter, r *http.Request) {
	if !requireAuth(w, r) {
		return
	}
	render(w, "about.html", map[string]interface{}{
		"Title": "О приложении",
	})
}
