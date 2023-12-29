package u_thread

type ThreadList []*Thread

func (tl *ThreadList) Append(in *Thread) {
	*tl = append(*tl, in)
}
