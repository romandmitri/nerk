package u_csv

import (
	"encoding/csv"
	"nerk-core/src/common/utility/u_error"
	"os"
)

func Read(path string) [][]string {
	f, err := os.Open(path)
	u_error.Handle(err)
	defer f.Close()

	csvReader := csv.NewReader(f)
	data, err := csvReader.ReadAll()
	u_error.Handle(err)

	return data
}
