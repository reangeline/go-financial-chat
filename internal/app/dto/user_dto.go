package dto

type CreateUserInputDTO struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

type CreateUserOutputDTO struct {
	ID       string `json:"id"`
	UserName string `json:"username"`
}
