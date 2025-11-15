package pr

type prHandler struct {
	service PRService
}

func NewPRHandler(service PRService) *prHandler {
	return &prHandler{service: service}
}
