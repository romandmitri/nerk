package u_message

type Status string

const (
	StatusError   Status = "error"
	StatusInfo    Status = "info"
	StatusSuccess Status = "success"
	StatusWarning Status = "warning"
)
