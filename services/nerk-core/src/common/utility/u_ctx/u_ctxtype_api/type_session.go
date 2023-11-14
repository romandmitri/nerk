package u_ctxtype_api

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_jwt"
)

type Session struct {
	tokenStruct u_jwt.TokenStruct
}

func SessionFromToken(tokenStruct u_jwt.TokenStruct) Session {
	return Session{
		tokenStruct: tokenStruct,
	}
}

func (s *Session) FeTo() json.RawMessage {
	if s == nil {
		return nil
	}
	return u_json.Encode(struct {
		Token string `json:"token"`
	}{
		Token: s.GetTokenString(),
	})
}

func (s Session) GetTokenString() string {
	return s.tokenStruct.SignAtDefault().String()
}

func (s Session) GetTokenContent() *u_jwt.ContentUserLogin {
	if claims, ok := s.tokenStruct.Token.Claims.(*u_jwt.Claims); ok {
		if content, ok := claims.Content.(*u_jwt.ContentUserLogin); ok {
			return content
		}
	}
	return nil
}

func (s Session) GetUserGuid() *u_guid.GUID {
	if content := s.GetTokenContent(); content != nil {
		return content.GuidUser.Pointer()
	}
	return nil
}

func (s Session) Pointer() *Session {
	return &s
}
