package constants

// API version and base paths
const (
	APIVersion    = "v1"
	APIPrefix     = "/api"
	BasePath      = APIPrefix + "/" + APIVersion
	EmptyBasePath = ""
)

const CurrentBasePath = BasePath

// API endpoints
const (
	HealthPath  = "/health"
	TradesPath  = "/trades"
	CandlesPath = "/candles"
)

const (
	SymbolParam     = "symbol"
	IntervalParam   = "interval"
	DefaultInterval = "1m"
)
