package state

type Screen string

const (
	AddProblem    Screen = "addproblem"
	DeleteProblem Screen = "deleteproblem"
	EditProblem   Screen = "editproblem"
	ListProblems  Screen = "listproblems"
	SolveProblem  Screen = "solveproblem"
	Start         Screen = "start"
)

type StateMsg struct {
	Screen Screen
	Data   any
}
