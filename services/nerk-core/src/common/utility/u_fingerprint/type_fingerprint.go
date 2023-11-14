package u_fingerprint

import "nerk-core/src/common/utility/u_guid"

type Fingerprint string

func New() Fingerprint {
	return Fingerprint(u_guid.New())
}

func (f Fingerprint) Pointer() *Fingerprint {
	return &f
}

func (f Fingerprint) String() string {
	return string(f)
}
