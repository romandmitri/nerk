package u_log

type ContextInterface interface {
	Log(LogInstruction)
	LogDebug(Location, Logic, Details)
	LogNotice(Location, Logic, Details)
	LogWarning(Location, Logic, Details)
	LogError(Location, Logic, Details)

	LogPointList() PointList
}
