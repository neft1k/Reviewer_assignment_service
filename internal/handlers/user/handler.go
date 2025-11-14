package user

type userHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *userHandler {
	return &userHandler{service: service}
}
