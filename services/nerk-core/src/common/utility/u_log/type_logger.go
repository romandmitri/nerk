package u_log

type LoggerInterface interface {
	Log(LogInstruction)
}

type LogInstruction struct {
	Ctx      ContextInterface
	Level    Level
	Location Location
	Logic    Logic
	Details  Details
}
