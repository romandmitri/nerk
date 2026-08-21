package mnist_v2

import (
	"encoding/csv"
	"io"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/modules/networks/class_v2"
	"os"
)

type EncoderCsv struct {
	Width  int
	Height int
}

func (e *EncoderCsv) Encode(row []string) *class_v2.Instance {
	stack := class_v2.ValueStack{}
	matrix := class_v2.ValueMatrixNew(e.Width, e.Height)
	for y := 0; y < e.Height; y++ {
		for x := 0; x < e.Width; x++ {
			v := row[1+y*e.Width+x]
			matrix[x][y] = class_v2.Value(u_float.StringFrom(v) / 255.0)
		}
	}
	stack.Append(matrix)
	return &class_v2.Instance{
		Label:  class_v2.Label(row[0]),
		Values: stack,
	}
}

func (e *EncoderCsv) EncodeList(path string, limit int) class_v2.InstanceList {
	instanceList := class_v2.InstanceList{}

	f, err := os.Open(path)
	u_error.Handle(err)
	defer f.Close()

	csvReader := csv.NewReader(f)
	_, err = csvReader.Read() // skip header
	u_error.Handle(err)

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		u_error.Handle(err)
		instanceList.Append(e.Encode(row))
		if limit == len(instanceList) {
			break
		}
	}

	return instanceList
}
