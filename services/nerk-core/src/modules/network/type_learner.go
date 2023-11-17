package network

type Learner struct {
	Rate Value
}

func LearnerNew() *Learner {
	return &Learner{
		Rate: 0.01,
		//Rate: 0.002,
	}
}
