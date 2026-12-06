package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

func TestProviderSendsVersionedUserAgent(t *testing.T) {
	var mu sync.Mutex
	var userAgents []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		userAgents = append(userAgents, r.Header.Get("User-Agent"))
		mu.Unlock()
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 42, "userId": "alice", "name": "Alice", "roleType": 1}})
	}))
	defer server.Close()

	p := New("1.2.3")().(*backlogProvider)
	p.clientOptions = []client.Option{client.WithHTTPClient(server.Client())}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"backlog": providerserver.NewProtocol6WithError(p)},
		Steps:                    []resource.TestStep{{Config: providerConfig(server.URL) + `data "backlog_users" "all" {}`}},
	})

	mu.Lock()
	defer mu.Unlock()
	if len(userAgents) == 0 {
		t.Fatal("no request reached the server")
	}
	for _, got := range userAgents {
		if got != "terraform-provider-backlog/1.2.3" {
			t.Errorf("User-Agent = %q, want terraform-provider-backlog/1.2.3", got)
		}
		if strings.Contains(got, "test-key") {
			t.Error("API key leaked into User-Agent")
		}
	}
}
