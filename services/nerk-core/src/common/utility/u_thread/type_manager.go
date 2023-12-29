package u_thread

import (
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_int"
	"runtime"
	"sync"
)

type Manager struct {
	Ctx u_ctx.Interface

	Threads ThreadList

	cnTask int
	chTask chan Task
	chQuit chan bool

	wg sync.WaitGroup
}

// Usage.
//  m := u_thread.ManagerNew(ctx, 8)
//	for i := 0; i < 32; i++ {
//		m.Execute(TaskHeavyNew())
//	}
//	m.Wait()
//	m.Close()

func ManagerNew(ctx u_ctx.Interface, max int) *Manager {
	m := &Manager{
		Ctx:    ctx,
		cnTask: 0,
		chTask: make(chan Task),
		chQuit: make(chan bool),
	}
	max = u_int.Min(max, runtime.NumCPU())
	for t := 0; t < max; t++ {
		m.Threads.Append(ThreadNew(m))
	}
	return m
}

func (m *Manager) Close() {
	close(m.chQuit)
}

func (m *Manager) Execute(in Task) {
	m.wg.Add(1)
	m.chTask <- in
}

func (m *Manager) Wait() {
	m.wg.Wait()
}
