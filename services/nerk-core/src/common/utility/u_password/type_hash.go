package u_password

import (
	"database/sql/driver"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

type Hash []byte

func (h Hash) Is(r Raw) bool {
	return bcrypt.CompareHashAndPassword(h, []byte(r)) == nil
}

// Scan implements sql.Scanner interface.
// https://husobee.github.io/golang/database/2015/06/12/scanner-valuer.html
func (h *Hash) Scan(in any) error {
	if in == nil {
		*h = nil
		return nil
	}
	if sv, err := driver.String.ConvertValue(in); err == nil {
		if s, ok := sv.(string); ok {
			*h = Hash(s)
			return nil
		}
	}
	return errors.New("failed to scan u_password.Hash")
}

func (h Hash) Pointer() *Hash {
	return &h
}
