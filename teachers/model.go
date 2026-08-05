package teachers

type Teacher struct {
	ID       int
	Name     string
	Email    string
	Password string
	Token    string
}

var Teachers = []Teacher{
	{ID: 1, Name: "Ali", Email: "ali@example.com", Password: "password1", Token: "637961b1-2129-4fe2-a7e6-013eee42e78a"},
	{ID: 2, Name: "Ayana", Email: "ayana@example.com", Password: "password2", Token: "token"},
}
