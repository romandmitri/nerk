package u_log

import (
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_string"
)

var chLog = make(chan QueueInstruction)

type QueueInstruction struct {
	In    LogInstruction
	Write func()
}

func Queue(in QueueInstruction) {
	if config.V.LogIsSync {
		Filter(in)
	} else {
		go Filter(in)
	}
}

func QueueListen() {
	for in := range chLog {
		Write(in)
	}
}

func Filter(in QueueInstruction) {
	if !IsLog(in.In) {
		return
	}
	if config.V.LogIsSync {
		Write(in)
	} else {
		chLog <- in
	}
}

func IsLog(in LogInstruction) bool {

	if !in.Level.IsHigherOrEqual(Level(config.V.LogVerbosity)) {
		return false
	}

	if in.Level.IsLower(LevelWarning) && !IsLogSpecific(in) {
		return false
	}

	return true
}

func IsLogSpecific(in LogInstruction) bool {

	whiteList := u_string.StringList{
		//"socket.ApiSocket",
	}
	blackList := u_string.StringList{
		//"m_psql",
		//"m_psql.Explain",
		"socket.ApiSocket",
	}

	if whiteList.IsPrefixOfAny(in.Location, in.Level) {
		return true
	}

	if len(whiteList) > 0 {
		return false
	}

	if blackList.IsPrefixOfAny(in.Location, in.Level) {
		return false
	}

	return true
}

func Write(in QueueInstruction) {
	defer u_error.Recover(func(r interface{}) {
		//println(fmt.Sprintf("r=%v", r))
		//println("stack", StackFromDebug())
		in.In.Ctx.LogError("entry_cron.Execute", "...recovered!", Details{
			"recover": r,
			"stack":   StackFromDebug(),
		})
	})
	in.Write()
}
