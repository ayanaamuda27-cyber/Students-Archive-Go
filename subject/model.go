package subjects

type Subject struct {
	ID   int
	Name string
}

var Subjects = []Subject{
	{ID: 5, Name: "Golang"},
	{ID: 2, Name: "PHP"},
}
