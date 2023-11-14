package u_log

// LoggerNull implements u_log.LoggerInterface interface.
type LoggerNull struct{}

func (l LoggerNull) Log(in LogInstruction) {
	//println("LoggerNull.Log")
}
