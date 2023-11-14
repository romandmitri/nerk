package u_http

type Encoding string

const (
	EncodingGzip Encoding = "gzip"
)

func (e Encoding) String() string {
	return string(e)
}
