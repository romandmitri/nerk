package u_thread

type ThreadTask func()

type Thread struct {
	Manager *Manager
}

func ThreadNew(manager *Manager) *Thread {
	go func() {
		for {
			select {
			case <-manager.chQuit:
				return
			case task := <-manager.chTask:
				task.Execute()
				manager.wg.Done()
			}
		}
	}()
	return &Thread{
		Manager: manager,
	}
}
