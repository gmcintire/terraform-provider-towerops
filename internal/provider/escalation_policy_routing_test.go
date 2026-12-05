package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccEscalationPolicyResource_routing(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"escalation_policies": {
			"repeat_count": 24, "routing_order": 0, "site_ids": []string{},
			"device_roles": []string{}, "alert_types": []string{}, "check_types": []string{},
		},
	}, "handoff_notifications_mode")

	full := testAccProviderConfig(api.URL()) + `
resource "towerops_escalation_policy" "test" {
  name                       = "Backhaul"
  ack_repage_minutes         = 15
  minimum_severity           = 2
  routing_order              = 5
  site_ids                   = ["site-1", "site-2"]
  device_roles               = ["backhaul"]
  alert_types                = ["device_down"]
  check_types                = ["ping"]
  handoff_notifications_mode = "always"
}
`
	trimmed := testAccProviderConfig(api.URL()) + `
resource "towerops_escalation_policy" "test" {
  name          = "Backhaul"
  routing_order = 5
  site_ids      = []
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: full,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "ack_repage_minutes", "15"),
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "minimum_severity", "2"),
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "routing_order", "5"),
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "site_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr("towerops_escalation_policy.test", "device_roles.*", "backhaul"),
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "handoff_notifications_mode", "always"),
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "repeat_count", "24"),
				),
			},
			{
				Config: trimmed,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("towerops_escalation_policy.test", "ack_repage_minutes"),
					resource.TestCheckResourceAttr("towerops_escalation_policy.test", "site_ids.#", "0"),
					func(*terraform.State) error {
						body := api.lastBody("escalation_policies")
						if v, ok := body["minimum_severity"]; !ok || v != nil {
							t.Errorf("update body minimum_severity = %v (present %v), want explicit null", v, ok)
						}
						return nil
					},
				),
			},
		},
	})
}
