package cifar10_v1

import (
	"bufio"
	_ "image/png"
	"io"
	"math"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/modules/networks/class_v2"
	"os"
)

type EncoderBinary struct {
	Labels class_v2.LabelList

	Width  int
	Height int
}

func (e *EncoderBinary) Encode(label byte, red []byte, green []byte, blue []byte) *class_v2.Instance {

	// https://www.cs.toronto.edu/~kriz/cifar.html

	vMax := math.Pow(2, 8) - 1 // 8bit

	stack := class_v2.ValueStack{
		class_v2.ValueMatrixNew(e.Width, e.Height),
		class_v2.ValueMatrixNew(e.Width, e.Height),
		class_v2.ValueMatrixNew(e.Width, e.Height),
	}

	for y := 0; y < e.Height; y++ {
		for x := 0; x < e.Width; x++ {
			p := y*e.Width + x
			stack[0][x][y] = class_v2.Value(float64(red[p]) / vMax)
			stack[1][x][y] = class_v2.Value(float64(green[p]) / vMax)
			stack[2][x][y] = class_v2.Value(float64(blue[p]) / vMax)
		}
	}

	return &class_v2.Instance{
		Label:  e.Labels[label],
		Values: stack,
	}
}

func (e *EncoderBinary) EncodeList(path string, limit int) class_v2.InstanceList {
	instanceList := class_v2.InstanceList{}

	var err error

	f, err := os.Open(path)
	u_error.Handle(err)
	defer f.Close()

	// https://stackoverflow.com/questions/61528083/processing-a-file-byte-by-byte-in-go
	byteReader := bufio.NewReader(f)

	for {
		// https://www.cs.toronto.edu/~kriz/cifar.html

		label, err := byteReader.ReadByte() // label
		if err == io.EOF {
			break
		}
		u_error.Handle(err)

		red := make([]byte, 1024)
		_, err = io.ReadFull(byteReader, red)
		u_error.Handle(err)

		green := make([]byte, 1024)
		_, err = io.ReadFull(byteReader, green)
		u_error.Handle(err)

		blue := make([]byte, 1024)
		_, err = io.ReadFull(byteReader, blue)
		u_error.Handle(err)

		instanceList.Append(e.Encode(label, red, green, blue))

		if limit == len(instanceList) {
			break
		}
	}

	return instanceList
}
