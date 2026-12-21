package toolguard

import (
	"strings"
	"testing"
)

func TestScrubSecretsDropsInfraCredentials(t *testing.T) {
	in := []string{"PATH=/bin", "AWAKENINGOFINSECTS_PG_DSN=postgres://a:b@pg/x", "AWAKENINGOFINSECTS_DOCKER_PROXY_TOKEN=t", "AWAKENINGOFINSECTS_GATEWAY_TOKEN=g", "POSTGRES_PASSWORD=p", "HOME=/tmp"}
	got := strings.Join(ScrubSecrets(in), " ")
	if got != "PATH=/bin HOME=/tmp" {
		t.Fatalf("ScrubSecrets = %q", got)
	}
}
