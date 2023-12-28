package mnist_v2

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"math"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/modules/networks/class_v2"
	"strings"

	_ "image/png"
)

type EncoderBase64 struct{}

func (e *EncoderBase64) Encode(dataUrl string) *class_v2.Instance {
	// https://stackoverflow.com/questions/33319759/go-base64-image-decode

	data := strings.Replace(dataUrl, "data:image/png;base64,", "", 1)

	decode, err := base64.StdEncoding.DecodeString(data)
	u_error.Handle(err)

	img, _, err := image.Decode(bytes.NewReader(decode))
	u_error.Handle(err)

	rect := img.Bounds()
	width := rect.Dx()
	height := rect.Dy()

	vMax := math.Pow(2, 16) - 1 // 16bit

	stack := class_v2.ValueStack{}
	matrix := class_v2.ValueMatrixNew(width, height)
	for x := rect.Min.X; x < width; x++ {
		for y := rect.Min.Y; y < height; y++ {
			c := img.At(x, y)
			v, _, _, _ := color.GrayModel.Convert(c).RGBA()
			matrix[x][y] = 1 - class_v2.Value(float64(v)/vMax)
		}
	}
	stack.Append(matrix)

	return &class_v2.Instance{
		Values: stack,
	}
}
