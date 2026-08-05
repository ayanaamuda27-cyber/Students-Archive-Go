package students

type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
}

var Students = []Student{
	{ID: 1, Name: "Ali", Age: 20, Grade: "A"},
	{ID: 2, Name: "Ayana", Age: 17, Grade: "C"},
}
