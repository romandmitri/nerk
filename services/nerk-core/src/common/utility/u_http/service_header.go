package u_http

import "encoding/base64"

func HeaderAuthorizationBasic(username string, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))
}

func HeaderAuthorizationBearer(token string) string {
	return "Bearer " + token
}
