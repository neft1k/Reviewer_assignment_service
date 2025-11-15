package user

type SetIsActiveServiceRequest struct {
	UserID   string
	IsActive bool
}

type UserService struct {
	UserID   string
	Username string
	TeamName string
	IsActive bool
}

type BulkDeactivateServiceRequest struct {
	TeamName string
	UserIDs  []string
}
