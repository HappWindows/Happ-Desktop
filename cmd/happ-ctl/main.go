package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/happ-proxy-tools/happ-ctl/internal/routing"
	"github.com/happ-proxy-tools/happ-ctl/internal/sub"
)

func main() {
	uri := flag.String("uri", "vless://00000000-0000-0000-0000-000000000000@de.example.com:443?security=reality", "Proxy share URI")
	flag.Parse()

	node, err := sub.ParseNodeURI(*uri)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERR:", err)
		os.Exit(1)
	}
	fmt.Printf("Happ 4.8.17 | scheme=%s | endpoint=%s:%s | security=%s\n", node.Scheme, node.Host, node.Port, node.Security)
	for _, r := range routing.DefaultSplitRules() {
		fmt.Printf("  rule %-26s -> %s\n", r.Matcher, r.Outbound)
	}
}
