package u_email

type EmailMasked string

func (em EmailMasked) String() string {
	return string(em)
}
