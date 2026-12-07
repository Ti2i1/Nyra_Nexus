package core

import (
	"strings"
	"time"
)

func providerTimeout(p Provider) time.Duration {
	n := p.TimeoutSeconds
	if n < 30 || n > 1800 {
		n = 600
	}
	return time.Duration(n) * time.Second
}
func addLocalOptions(params map[string]any, p Provider, stream bool) {
	if !strings.HasPrefix(p.Endpoint, "http://") {
		return
	}
	if p.Thinking == "off" || p.Thinking == "on" {
		params["chat_template_kwargs"] = map[string]bool{"enable_thinking": p.Thinking == "on"}
	}
	if p.ReportUsage && stream {
		params["stream_options"] = map[string]bool{"include_usage": true}
	}
}
