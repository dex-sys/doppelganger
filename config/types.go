package config

// Config holds the configuration for the attack.
type Config struct {
	URL          string
	Method       string
	ReqFile      string
	Threads      int
	AttackType   string
	Payload      string
	Headers      string
	Proxy        string
	Timeout      int
	Insecure     bool
	Verbose      bool
	MatchSize    int
	MatchStatus  int
	Repeat       int
	Delay        int
	WarmUp       bool
	Grep         string
	AutoDetect   bool
	TimeAnalysis bool
}

// Request holds the request configuration.
type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    string
}
