package domain

type Todo struct {
	ID        int
	Title     string
	Completed bool
	UserID    int
}

func PendingTodos(todos []Todo) []Todo {
	pending := make([]Todo, 0, len(todos))
	for _, t := range todos {
		if !t.Completed {
			pending = append(pending, t)
		}
	}
	return pending
}
