package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccDeviceResource_transportIntervalsAndLifecycle(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"devices": {
			"organization_id":        "org-1",
			"monitoring_enabled":     true,
			"snmp_enabled":           false,
			"snmp_version":           "2c",
			"snmp_port":              161,
			"snmp_transport":         "udp",
			"device_role":            "other",
			"check_interval_seconds": 300,
			"ping_interval_seconds":  60,
		},
	}, "snmp_community", "snmpv3_auth_password", "snmpv3_priv_password")

	full := testAccProviderConfig(api.URL()) + `
resource "towerops_device" "test" {
  site_id                = "site-1"
  name                   = "core-1"
  ip_address             = "192.0.2.10"
  device_role            = "cpe"
  snmp_enabled           = true
  snmp_transport         = "tcp"
  snmp_community         = "s3cret"
  check_interval_seconds = 600
  ping_interval_seconds  = 30
  purchased_on           = "2024-02-01"
  warranty_expires_on    = "2027-02-01"
  eol_on                 = "2030-01-01"
}
`
	trimmed := testAccProviderConfig(api.URL()) + `
resource "towerops_device" "test" {
  site_id        = "site-1"
  name           = "core-1"
  ip_address     = "192.0.2.10"
  device_role    = "cpe"
  snmp_enabled   = true
  snmp_transport = "tcp"
  snmp_community = "s3cret"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: full,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("towerops_device.test", "device_role", "cpe"),
					resource.TestCheckResourceAttr("towerops_device.test", "snmp_transport", "tcp"),
					resource.TestCheckResourceAttr("towerops_device.test", "snmp_community", "s3cret"),
					resource.TestCheckResourceAttr("towerops_device.test", "check_interval_seconds", "600"),
					resource.TestCheckResourceAttr("towerops_device.test", "ping_interval_seconds", "30"),
					resource.TestCheckResourceAttr("towerops_device.test", "purchased_on", "2024-02-01"),
					resource.TestCheckResourceAttr("towerops_device.test", "warranty_expires_on", "2027-02-01"),
					resource.TestCheckResourceAttr("towerops_device.test", "eol_on", "2030-01-01"),
					func(*terraform.State) error {
						if got := api.lastBody("devices")["snmp_community"]; got != "s3cret" {
							t.Errorf("create body snmp_community = %v, want s3cret", got)
						}
						return nil
					},
				),
			},
			{
				Config: trimmed,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("towerops_device.test", "eol_on"),
					// check_interval_seconds falls back to its default of 300.
					resource.TestCheckResourceAttr("towerops_device.test", "check_interval_seconds", "300"),
					// ping_interval_seconds keeps its last value when dropped from config.
					resource.TestCheckResourceAttr("towerops_device.test", "ping_interval_seconds", "30"),
				),
			},
		},
	})
}
