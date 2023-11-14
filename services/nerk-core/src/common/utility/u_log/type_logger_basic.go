package u_log

// LoggerBasic implements u_log.LoggerInterface interface.
type LoggerBasic struct{}

func (l LoggerBasic) Log(in LogInstruction) {
	// TODO: reidenzon - Something interesting!
	println("LoggerBasic.Log", in.Level, in.Location, in.Logic)
}
