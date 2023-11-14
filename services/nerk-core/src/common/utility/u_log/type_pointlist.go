package u_log

type PointList []Point

func (pl *PointList) Append(p Point) {
	*pl = append(*pl, p)
}
