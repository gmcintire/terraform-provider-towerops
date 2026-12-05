package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccSiteResource_fieldBriefAndDefaults(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"sites": {"display_order": 0, "organization_id": "org-1"},
	}, "snmp_community")

	full := testAccProviderConfig(api.URL()) + `
resource "towerops_site" "test" {
  name           = "Hilltop"
  description    = "North ridge tower"
  contact_name   = "Pat"
  contact_phone  = "555-0100"
  access_notes   = "Call ahead"
  gate_code      = "1234"
  power_feed     = "Utility + generator"
  landlord       = "County"
  circuit_id     = "CKT-9"
  display_order  = 3
  snmp_version   = "2c"
  snmp_port      = 1161
  snmp_transport = "tcp"
  agent_token_id = "agent-1"
  parent_site_id = "site-0"
}
`
	trimmed := testAccProviderConfig(api.URL()) + `
resource "towerops_site" "test" {
  name           = "Hilltop"
  description    = "North ridge tower"
  display_order  = 3
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: full,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("towerops_site.test", "description", "North ridge tower"),
					resource.TestCheckResourceAttr("towerops_site.test", "contact_name", "Pat"),
					resource.TestCheckResourceAttr("towerops_site.test", "gate_code", "1234"),
					resource.TestCheckResourceAttr("towerops_site.test", "circuit_id", "CKT-9"),
					resource.TestCheckResourceAttr("towerops_site.test", "display_order", "3"),
					resource.TestCheckResourceAttr("towerops_site.test", "snmp_port", "1161"),
					resource.TestCheckResourceAttr("towerops_site.test", "snmp_transport", "tcp"),
					resource.TestCheckResourceAttr("towerops_site.test", "agent_token_id", "agent-1"),
					resource.TestCheckResourceAttr("towerops_site.test", "parent_site_id", "site-0"),
					resource.TestCheckResourceAttr("towerops_site.test", "organization_id", "org-1"),
				),
			},
			{
				// Removing optional fields from config must clear them on the
				// server, or the next refresh shows drift.
				Config: trimmed,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("towerops_site.test", "gate_code"),
					resource.TestCheckNoResourceAttr("towerops_site.test", "contact_name"),
					func(*terraform.State) error {
						body := api.lastBody("sites")
						if v, ok := body["gate_code"]; !ok || v != nil {
							t.Errorf("update body gate_code = %v (present %v), want explicit null", v, ok)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccSiteResource_removingCoordinatesClearsThem(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"sites": {"display_order": 0, "organization_id": "org-1"},
	})

	withCoords := testAccProviderConfig(api.URL()) + `
resource "towerops_site" "test" {
  name      = "Hilltop"
  latitude  = 33.4356
  longitude = -96.0028
}
`
	withoutCoords := testAccProviderConfig(api.URL()) + `
resource "towerops_site" "test" {
  name = "Hilltop"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: withCoords,
				Check:  resource.TestCheckResourceAttr("towerops_site.test", "latitude", "33.4356"),
			},
			{
				Config: withoutCoords,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("towerops_site.test", "latitude"),
					resource.TestCheckNoResourceAttr("towerops_site.test", "longitude"),
					func(*terraform.State) error {
						body := api.lastBody("sites")
						for _, key := range []string{"latitude", "longitude"} {
							if v, ok := body[key]; !ok || v != nil {
								t.Errorf("update body %s = %v (present %v), want explicit null", key, v, ok)
							}
						}
						return nil
					},
				),
			},
		},
	})
}
