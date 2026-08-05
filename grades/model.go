package grades

type Grade struct {
	ID        int
	StudentID int
	SubjectID int
	Score     float64
}

var Grades = []Grade{
	{ID: 1, StudentID: 1, SubjectID: 1, Score: 98},
	{ID: 2, StudentID: 2, SubjectID: 2, Score: 85},
	{ID: 3, StudentID: 2, SubjectID: 2, Score: 92},
}
