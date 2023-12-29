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
				manager.wg.Add(1)
				task.Execute()
				manager.wg.Done()
			}
		}
	}()
	return &Thread{
		Manager: manager,
	}
}
