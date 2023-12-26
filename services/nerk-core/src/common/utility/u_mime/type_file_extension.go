package u_mime

type FileExtension string

func (fe FileExtension) String() string {
	return string(fe)
}
