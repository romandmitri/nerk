package u_http

type Cache string

const (
	CacheNone            Cache = "none"
	CachePrivate         Cache = "private"
	CachePublicImmutable Cache = "public-immutable"
	CachePublicMutable   Cache = "public-mutable"
)

type CacheInfo struct {
	Type    Cache
	Control string
}

// https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Cache-Control

var cacheInfoMap = make(map[Cache]CacheInfo)
var cacheInfoList = []CacheInfo{
	{
		Type:    CacheNone,
		Control: "no-cache",
	},
	{
		Type:    CachePrivate,
		Control: "private, max-age=10",
	},
	{
		Type:    CachePublicImmutable,
		Control: "public, max-age=604800, immutable",
	},
	{
		Type:    CachePublicMutable,
		Control: "public, max-age=300",
	},
}

func (c Cache) GetInfo() CacheInfo {
	if info, ok := cacheInfoMap[c]; ok {
		return info
	}
	return CacheInfo{
		Type:    c,
		Control: "",
	}
}
