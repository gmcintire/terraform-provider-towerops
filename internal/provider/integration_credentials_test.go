package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccIntegrationResource_credentials(t *testing.T) {
	secrets := []string{"api_key", "api_secret", "api_token", "client_id", "client_secret",
		"api_url", "instance_url", "webhook_token", "webhook_key", "config"}
	api := newEchoServer(t, map[string]map[string]any{
		"integrations": {"enabled": true, "sync_interval_minutes": 60},
	}, secrets...)

	config := func(key string) string {
		return testAccProviderConfig(api.URL()) + `
resource "towerops_integration" "test" {
  provider_type = "splynx"
  api_key       = "` + key + `"
  api_secret    = "secret-1"
  api_url       = "https://isp.example.com"
  config = {
    write_back_notes = true
  }
}
`
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: config("key-1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("towerops_integration.test", "api_key", "key-1"),
					resource.TestCheckResourceAttr("towerops_integration.test", "config.write_back_notes", "true"),
					func(*terraform.State) error {
						body := api.lastBody("integrations")
						if body["api_key"] != "key-1" || body["api_secret"] != "secret-1" || body["api_url"] != "https://isp.example.com" {
							t.Errorf("create body credentials = %v, want top-level api_key, api_secret, api_url", body)
						}
						if _, nested := body["credentials"]; nested {
							t.Errorf("create body has a credentials key the API drops: %v", body)
						}
						cfg, _ := body["config"].(map[string]any)
						if cfg["write_back_notes"] != true {
							t.Errorf("create body config = %v, want write_back_notes true", body["config"])
						}
						return nil
					},
				),
			},
			{
				Config: config("key-2"),
				Check: func(*terraform.State) error {
					if got := api.lastBody("integrations")["api_key"]; got != "key-2" {
						t.Errorf("update body api_key = %v, want key-2", got)
					}
					return nil
				},
			},
		},
	})
}

func TestAccIntegrationResource_removalsReachServer(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"integrations": {"enabled": true, "sync_interval_minutes": 60},
	}, "api_key", "api_secret", "api_url", "config")

	full := testAccProviderConfig(api.URL()) + `
resource "towerops_integration" "test" {
  provider_type = "splynx"
  api_key       = "key-1"
  api_secret    = "secret-1"
  api_url       = "https://isp.example.com"
  config = {
    write_back_notes    = true
    include_identifiers = true
  }
}
`
	trimmed := testAccProviderConfig(api.URL()) + `
resource "towerops_integration" "test" {
  provider_type = "splynx"
  api_key       = "key-1"
  api_url       = "https://isp.example.com"
  config = {
    include_identifiers = true
  }
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{Config: full},
			{
				Config: trimmed,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("towerops_integration.test", "api_secret"),
					resource.TestCheckNoResourceAttr("towerops_integration.test", "config.write_back_notes"),
					func(*terraform.State) error {
						body := api.lastBody("integrations")
						if v, ok := body["api_secret"]; !ok || v != nil {
							t.Errorf("update body api_secret = %v (present %v), want explicit null", v, ok)
						}
						if v, ok := body["api_key"]; !ok || v != "key-1" {
							t.Errorf("update body api_key = %v (present %v), want key-1", v, ok)
						}
						cfg, _ := body["config"].(map[string]any)
						if cfg["write_back_notes"] != false || cfg["include_identifiers"] != true {
							t.Errorf("update body config = %v, want write_back_notes false, include_identifiers true", body["config"])
						}
						return nil
					},
				),
			},
		},
	})
}
