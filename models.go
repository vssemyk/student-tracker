package main

type User struct {
	ID       int
	Username string
	Password string
}

type Task struct {
	ID            int
	SubjectID     int
	Title         string
	Category      string
	Deadline      string
	DeadlineRaw   string
	Status        string
	SubjectName   string
	DeadlineClass string
}

type Subject struct {
	ID         int
	UserID     int
	Name       string
	Teacher    string
	TotalTasks int
	DoneTasks  int
	Tasks      []Task
}

type Schedule struct {
	ID          int
	UserID      int
	SubjectID   int
	DayOfWeek   int
	StartTime   string
	EndTime     string
	Room        string
	Teacher     string
	WeekType    int
	SubjectName string
	LessonType  string
}

type Grade struct {
	ID          int
	UserID      int
	SubjectID   int
	SubjectName string
	ControlForm string
	Notes       string
	Date        string
	DateRaw     string
	Grade       string
	DoneTasks   int
	TotalTasks  int
}
