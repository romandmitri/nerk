package u_message

type Message struct {
	Content string  `json:"content"`
	Display Display `json:"display"`
	Status  Status  `json:"status"`
}
