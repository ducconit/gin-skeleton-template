package services

type Services struct {
	UserService *UserService
}

type UserService struct {
}

func New() *Services {
	return &Services{
		UserService: &UserService{},
	}
}
