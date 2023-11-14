package entry_api

type StartInstruction struct {
	chOpen  chan bool
	chClose chan bool
	Port    int
}

func StartInstructionNew() StartInstruction {
	return StartInstruction{
		chOpen:  make(chan bool),
		chClose: make(chan bool),
		Port:    3001,
	}
}
