package toolguard

import (
	"strings"
	"testing"
)

func TestScrubSecretsDropsInfraCredentials(t *testing.T) {
	in := []string{"PATH=/bin", "JINGZHE_PG_DSN=postgres://a:b@pg/x", "JINGZHE_DOCKER_PROXY_TOKEN=t", "JINGZHE_GATEWAY_TOKEN=g", "POSTGRES_PASSWORD=p", "HOME=/tmp"}
	got := strings.Join(ScrubSecrets(in), " ")
	if got != "PATH=/bin HOME=/tmp" {
		t.Fatalf("ScrubSecrets = %q", got)
	}
}
