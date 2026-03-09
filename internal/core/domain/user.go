package domain

type User struct {
	ID        int
	FirstName string
	LastName  string
	Age       int
}

func (u User) FullName() string {
	return u.FirstName + " " + u.LastName
}

func (u User) Status() string {
	if u.Age > 50 {
		return "Veteran"
	}
	return "Rookie"
}
