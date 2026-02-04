package dto

type RegisterUserInput struct {
	Login      string `json:"login"`
	Password   string `json:"password"`
	Email      string `json:"email"`
	Username   string `json:"username"`
	Age        int    `json:"age"`
	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
	LastName   string `json:"last_name"`
}

type LoginInPut struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type RefreshSession struct {
	Username string `json:"user_id"`
}
