package config

import (
	"nerk-core/src/common/utility/u_version"
	"time"
)

type values struct {

	// App.
	AppEntry     string
	AppRoot      string
	AppTmp       string
	AppTimeStart time.Time
	AppVersion   u_version.Version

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

	// Path.
	PathRoot     string // ie: "/src/romandmitri/nerk"
	PathRootCore string // ie: "/src/romandmitri/nerk/services/nerk-core"

	// Url.
	UrlBase    string // ie: "http://localhost"
	UrlDiagram string
}
