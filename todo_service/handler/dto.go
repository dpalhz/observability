package handler

type UserDTO struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type TodoDTO struct {
	Id    int     `json:"id"`
	Title string  `json:"title"`
	User  UserDTO `json:"user"`
}
