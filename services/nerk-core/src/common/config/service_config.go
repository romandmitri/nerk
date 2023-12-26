package config

import (
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_os"
	"os"
	"strconv"
	"strings"
	"time"
)

func Load() {

	// App.
	V.AppEntry = u_os.GetArgIndex(1)
	V.AppRoot = "/src"
	V.AppTmp = "/tmp"
	V.AppTimeStart = time.Now()
	V.AppVersion = "0.2.0"

	// Authentication.
	V.AuthenticationJwtDuration = initInt("NERK_CORE_AUTHENTICATION_JWT_DURATION", 10) // minutes
	V.AuthenticationJwtSecret = initByte("NERK_CORE_AUTHENTICATION_JWT_SECRET", "MISSING")

	// Database.
	V.DatabaseHost = initString("NERK_CORE_DATABASE_HOST", "nerk-database")
	V.DatabaseName = initString("NERK_CORE_DATABASE_NAME", "postgres")
	V.DatabasePass = initString("NERK_CORE_DATABASE_PASS", "postgres")
	V.DatabasePort = initInt("NERK_CORE_DATABASE_PORT", 5432)
	V.DatabaseUser = initString("NERK_CORE_DATABASE_USER", "postgres")

	// Debug.
	V.DebugIsDatabaseExplain = initBool("YARDIE_CORE_DEBUG_IS_DATABASE_EXPLAIN", false)
	V.DebugIsResponseIndent = initBool("YARDIE_CORE_DEBUG_IS_RESPONSE_INDENT", false)

	// Host.
	V.Hostname = initString("HOSTNAME", "nerk-core")

	// Log.
	V.LogFormat = initString("NERK_CORE_LOG_FORMAT", "json")
	V.LogIsSuppress = initBool("NERK_CORE_LOG_IS_SUPPRESS", false)
	V.LogIsSync = initBool("NERK_CORE_LOG_IS_SYNC", false)
	V.LogVerbosity = initString("NERK_CORE_LOG_VERBOSITY", "default")

	// Path.
	V.PathRoot = initString("NERK_CORE_PATH_ROOT", "MISSING")
	V.PathRootCore = V.PathRoot + "/services/nerk-core"

	// Url.
	V.UrlBase = initString("NERK_CORE_URL_BASE", "MISSING")
	V.UrlDiagram = initString("NERK_CORE_URL_DIAGRAM", "http://nerk-diagram")
}

func initBool(key string, def bool) bool {
	if valueFromEnv, isSet := os.LookupEnv(key); isSet {
		value, err := strconv.ParseBool(valueFromEnv)
		u_error.Handle(err)
		return value
	}
	return def
}

func initByte(key string, def string) []byte {
	return []byte(initString(key, def))
}

func initInt(key string, defaultValue int) int {
	if valueFromEnv, isSet := os.LookupEnv(key); isSet {
		value, err := strconv.Atoi(valueFromEnv)
		u_error.Handle(err)
		return value
	}
	return defaultValue
}

func initString(key string, def string) string {
	if valueFromEnv, isSet := os.LookupEnv(key); isSet {
		return valueFromEnv
	}
	return def
}

func initStringList(key string, separator string, defaultValue []string) []string {
	if value, ok := os.LookupEnv(string(key)); ok {
		return strings.Split(value, separator)
	}
	return defaultValue
}
