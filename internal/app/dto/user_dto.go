package dto

type CreateUserInputDTO struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
}

type CreateUserOutputDTO struct {
	ID       string `json:"id"`
	UserName string `json:"user_name"`
}
