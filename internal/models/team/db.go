package team

type TeamDB struct {
	Name string
}

type UserDB struct {
	ID       string
	Username string
	TeamName string
	IsActive bool
}
