package dto

type CreateUserInputDTO struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
}

type CreateUserOutputDTO struct {
	IDUser   string `json:"id_user"`
	UserName string `json:"user_name"`
}
