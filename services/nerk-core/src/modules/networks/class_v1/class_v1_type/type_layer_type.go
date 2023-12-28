package class_v1_type

import "nerk-core/src/common/utility/u_color"

type LayerType string

const (
	LayerTypeInput  LayerType = "input"
	LayerTypeHidden LayerType = "hidden"
	LayerTypeOutput LayerType = "output"
	LayerTypeTruth  LayerType = "truth"
)

func (t LayerType) CliString() string {
	return u_color.CliMagenta(t.String())
}

func (t LayerType) String() string {
	return string(t)
}
