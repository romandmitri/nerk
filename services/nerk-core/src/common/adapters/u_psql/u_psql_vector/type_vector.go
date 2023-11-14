package u_psql_vector

import (
	"fmt"
	"regexp"
	"strings"
)

type Vector struct {
	Items ItemList
}

func VectorNew() Vector {
	return Vector{
		Items: ItemList{},
	}
}

func (v *Vector) A(c string) { v.Add(WeightA, c) }
func (v *Vector) B(c string) { v.Add(WeightB, c) }
func (v *Vector) C(c string) { v.Add(WeightC, c) }
func (v *Vector) D(c string) { v.Add(WeightD, c) }

func (v *Vector) Add(w Weight, content string) {
	v.Items = append(v.Items, Item{
		Content: content,
		Weight:  w,
	})
}

var regexpVector = regexp.MustCompile("[^a-zA-Z0-9 _-]")

func (v Vector) DbTo() string {

	vector := "''"
	vectorParts := make([]string, 0)

	for _, item := range v.Items {
		content := regexpVector.ReplaceAllString(strings.TrimSpace(item.Content), "")
		if len(content) > 0 {
			vectorPart := fmt.Sprintf(`setweight(to_tsvector('simple', unaccent('%s')), '%s')`, content, item.Weight)
			vectorParts = append(vectorParts, vectorPart)
		}
	}

	if len(vectorParts) > 0 {
		vector = strings.Join(vectorParts, ` || `)
	}

	return vector
}
