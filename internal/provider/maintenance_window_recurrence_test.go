package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccMaintenanceWindowResource_recurrenceAndStatusPage(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"maintenance_windows": {
			"recurring": false, "timezone": "Etc/UTC", "suppress_alerts": true,
			"exclude_from_uptime": true, "announce_on_status_page": false,
		},
	})

	full := testAccProviderConfig(api.URL()) + `
resource "towerops_maintenance_window" "test" {
  name                    = "Weekly firmware"
  starts_at               = "2026-01-04T08:00:00Z"
  ends_at                 = "2026-01-04T10:00:00Z"
  recurring               = true
  recurrence_rule         = "FREQ=WEEKLY;BYDAY=SU"
  timezone                = "America/Chicago"
  exclude_from_uptime     = false
  announce_on_status_page = true
  public_title            = "Scheduled maintenance"
}
`
	trimmed := testAccProviderConfig(api.URL()) + `
resource "towerops_maintenance_window" "test" {
  name      = "Weekly firmware"
  starts_at = "2026-01-04T08:00:00Z"
  ends_at   = "2026-01-04T10:00:00Z"
  recurring = false
  timezone  = "America/Chicago"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: full,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("towerops_maintenance_window.test", "recurring", "true"),
					resource.TestCheckResourceAttr("towerops_maintenance_window.test", "recurrence_rule", "FREQ=WEEKLY;BYDAY=SU"),
					resource.TestCheckResourceAttr("towerops_maintenance_window.test", "timezone", "America/Chicago"),
					resource.TestCheckResourceAttr("towerops_maintenance_window.test", "exclude_from_uptime", "false"),
					resource.TestCheckResourceAttr("towerops_maintenance_window.test", "announce_on_status_page", "true"),
					resource.TestCheckResourceAttr("towerops_maintenance_window.test", "public_title", "Scheduled maintenance"),
				),
			},
			{
				Config: trimmed,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("towerops_maintenance_window.test", "recurrence_rule"),
					resource.TestCheckNoResourceAttr("towerops_maintenance_window.test", "public_title"),
					func(*terraform.State) error {
						body := api.lastBody("maintenance_windows")
						if v, ok := body["recurrence_rule"]; !ok || v != nil {
							t.Errorf("update body recurrence_rule = %v (present %v), want explicit null", v, ok)
						}
						return nil
					},
				),
			},
		},
	})
}
