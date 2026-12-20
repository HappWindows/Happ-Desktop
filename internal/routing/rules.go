package routing

type Rule struct {
	Matcher  string
	Outbound string
}

func DefaultSplitRules() []Rule {
	return []Rule{
		{Matcher: "geoip:private", Outbound: "direct"},
		{Matcher: "geosite:category-ads-all", Outbound: "block"},
		{Matcher: "network:tcp,udp", Outbound: "proxy"},
	}
}
