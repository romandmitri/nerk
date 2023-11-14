package u_mime

type MimeTypeList []MimeType

func (ml MimeTypeList) IsHas(in MimeType) bool {
	for _, m := range ml {
		if m == in {
			return true
		}
	}
	return false
}
