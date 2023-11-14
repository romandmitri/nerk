package u_password

import (
	"golang.org/x/crypto/bcrypt"
	"nerk-core/src/common/utility/u_error"
)

type Raw string

func RawString(in *string) *Raw {
	if in == nil {
		return nil
	}
	return Raw(*in).Pointer()
}

func (r Raw) Hash() Hash {
	bytes, err := bcrypt.GenerateFromPassword([]byte(r), bcrypt.DefaultCost)
	u_error.Handle(err)
	return bytes
}

func (r *Raw) HashPointer() *Hash {
	if r == nil {
		return nil
	}
	return r.Hash().Pointer()
}

func (r Raw) Pointer() *Raw {
	return &r
}

func (r Raw) String() string {
	return string(r)
}
