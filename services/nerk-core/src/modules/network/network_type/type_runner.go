package network_type

type Runner interface {
	Execute()
	PumlDiagram() string
	Type() RunnerType
}
