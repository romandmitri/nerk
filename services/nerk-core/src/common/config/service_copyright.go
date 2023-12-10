package config

import (
	"fmt"
	"time"
)

func Copyright() string {
	return fmt.Sprintf("%s © %s [%s] v%s",
		"Nerk",
		time.Now().Format("20060102 15:04Z"),
		V.UrlBase,
		V.AppVersion,
	)
}
