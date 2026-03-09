package domain

type DashboardResult struct {
	ID               int
	FullName         string
	Status           string
	PendingTaskCount int
	NextUrgentTask   string
	HasUrgentTask    bool
	Warning          string
}
