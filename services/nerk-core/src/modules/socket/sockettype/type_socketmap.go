package sockettype

type SocketMap map[*Socket]bool

func SocketMapNew() SocketMap {
	return SocketMap{}
}

func (sm *SocketMap) Append(s *Socket) {
	(*sm)[s] = true
}

func (sm *SocketMap) Close(s *Socket) {
	delete(*sm, s)
	_ = s.Conn.Close()
}

func (sm *SocketMap) Send(m MessageSend) {
	for s, _ := range *sm {
		go s.Send(m)
	}
}
