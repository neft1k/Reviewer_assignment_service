package team

type TeamMemberService struct {
	UserID   string
	Username string
	IsActive bool
}

type TeamService struct {
	TeamName string
	Members  []TeamMemberService
}

type TeamGetService struct {
	TeamName string
}
