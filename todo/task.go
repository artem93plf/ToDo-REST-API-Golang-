package todo

import "time"

type Task struct {
	Title       string
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

func NewTask(title, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}
}

func (t *Task) Complete() {
	CompleteTime := time.Now()
	t.Completed = true
	t.CompletedAt = &CompleteTime
}

func (t *Task) UnComplete() {
	t.Completed = false
	t.CompletedAt = nil
}
