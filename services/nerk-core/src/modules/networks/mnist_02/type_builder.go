package mnist_02

type Builder interface {
	Build(NetworkInstruction) *Network
	Type() BuilderType
}
