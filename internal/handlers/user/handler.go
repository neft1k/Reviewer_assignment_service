package user

type userHandler struct {
	service   UserService
	prService PullRequestService
}

func NewUserHandler(service UserService, prService PullRequestService) *userHandler {
	return &userHandler{
		service:   service,
		prService: prService,
	}
}
