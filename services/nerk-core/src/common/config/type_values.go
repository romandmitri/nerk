package config

import "time"

type values struct {

	// App.
	AppEntry     string
	AppRoot      string
	AppTmp       string
	AppTimeStart time.Time
	AppVersion   string

	// Authentication.
	AuthenticationJwtDuration int // minutes
	AuthenticationJwtSecret   []byte

	// Database.
	DatabaseHost string
	DatabaseName string
	DatabasePass string
	DatabasePort int
	DatabaseUser string

	// Debug.
	DebugIsDatabaseExplain bool
	DebugIsResponseIndent  bool

	// Host.
	Hostname string

	// Log.
	LogFormat     string
	LogIsSuppress bool
	LogIsSync     bool
	LogVerbosity  string

	// Url., ie: "http://localhost"
	UrlBase string
}
