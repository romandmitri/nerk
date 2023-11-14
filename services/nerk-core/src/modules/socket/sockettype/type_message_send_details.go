package sockettype

type MessageSendDetails interface {
	FeTo(*Socket) MessageSendDetailsFe
	IsSend(*Socket) bool
	TypeGet() MessageSendType
}

type MessageSendDetailsFe interface {
}
