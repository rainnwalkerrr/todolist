package todo

import "time"

type Task struct {
	Id          int
	Title       string
	Description string
	Completed   bool

	CreateTime    time.Time
	CompletedTime *time.Time
}

func NewTask(title string, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		Completed:   false,

		CreateTime:    time.Now(),
		CompletedTime: nil,
	}
}

func (t *Task) Complete() {
	completeTime := time.Now()

	t.Completed = true
	t.CompletedTime = &completeTime
}

func (t *Task) Uncomplete() {
	t.Completed = false
	t.CompletedTime = nil
}
