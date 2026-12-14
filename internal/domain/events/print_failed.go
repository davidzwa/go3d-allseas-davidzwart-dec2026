package events

type PrintFailed struct {
	Filepath string
	Reason   string
}
