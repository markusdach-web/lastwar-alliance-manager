package app

import (
	"net/url"
	"os"
	"strings"
)

// tipJarURL is the operator's own donation page (TIP_JAR_URL), or "" when none is set.
// Only an https address counts: the value becomes a link on a page.
func tipJarURL() string {
	raw := strings.TrimSpace(os.Getenv("TIP_JAR_URL"))
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return raw
}
