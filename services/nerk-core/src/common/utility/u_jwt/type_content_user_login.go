package u_jwt

import (
	"nerk-core/src/common/utility/u_guid"
)

// ContentUserLogin implements Content interface.
type ContentUserLogin struct {
	GuidUser u_guid.GUID `json:"guidUser,omitempty"`
}
