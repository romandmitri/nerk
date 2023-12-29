package u_thread

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_int"
	"time"
)

type TaskHeavy struct {
	Guid     u_guid.GUID
	Duration time.Duration
}

var n = 0

func TaskHeavyNew() *TaskHeavy {
	n++
	return &TaskHeavy{
		//Guid:     u_guid.NewShort(),
		Guid: u_guid.GUID(fmt.Sprintf("%d", n)),
		//Duration: time.Second * 2,
		Duration: time.Second * time.Duration(u_int.RandomMinMax(1, 5)),
	}
}

func (t *TaskHeavy) Execute() {
	// https://stackoverflow.com/questions/41079492/how-to-artificially-increase-cpu-usage
	u_cli.PrintLn(fmt.Sprintf("TaskHeavy... [%s] START", t.Guid))
	chQuit := make(chan bool)
	go func() {
		for {
			select {
			case <-chQuit:
				return
			default:
			}
		}
	}()
	time.Sleep(t.Duration)
	close(chQuit)
	u_cli.PrintLn(fmt.Sprintf("TaskHeavy... [%s] END", t.Guid))
}
