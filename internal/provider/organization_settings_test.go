package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOrganizationResource_settings(t *testing.T) {
	api := newEchoServer(t, map[string]map[string]any{
		"organization": {
			"name": "Example", "slug": "example", "use_sites": true,
			"subscription_plan": "pro", "weather_units": "imperial",
			"temperature_units": "fahrenheit", "snmp_version": "2c", "snmp_port": 161,
			"snmp_transport": "udp", "mikrotik_enabled": false, "mikrotik_ssh_port": 22,
			"mikrotik_use_ssl": true,
		},
	}, "snmp_community", "snmpv3_auth_password", "snmpv3_priv_password", "mikrotik_password",
		"default_escalation_policy_id", "alert_routing")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(api.URL()),
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(api.URL()) + `
resource "towerops_organization" "test" {
  use_sites                    = true
  temperature_units            = "celsius"
  weather_units                = "metric"
  snmp_version                 = "3"
  snmpv3_security_level        = "authPriv"
  snmpv3_username              = "monitor"
  snmpv3_auth_protocol         = "SHA"
  snmpv3_auth_password         = "auth-secret"
  mikrotik_enabled             = true
  mikrotik_username            = "api"
  mikrotik_password            = "mt-secret"
  mikrotik_port                = 8729
  default_agent_token_id       = "agent-1"
  default_escalation_policy_id = "policy-1"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("towerops_organization.test", "temperature_units", "celsius"),
					resource.TestCheckResourceAttr("towerops_organization.test", "snmp_version", "3"),
					resource.TestCheckResourceAttr("towerops_organization.test", "snmp_port", "161"),
					resource.TestCheckResourceAttr("towerops_organization.test", "snmpv3_username", "monitor"),
					resource.TestCheckResourceAttr("towerops_organization.test", "mikrotik_port", "8729"),
					resource.TestCheckResourceAttr("towerops_organization.test", "mikrotik_ssh_port", "22"),
					resource.TestCheckResourceAttr("towerops_organization.test", "mikrotik_password", "mt-secret"),
					resource.TestCheckResourceAttr("towerops_organization.test", "default_escalation_policy_id", "policy-1"),
					resource.TestCheckResourceAttr("towerops_organization.test", "subscription_plan", "pro"),
					func(*terraform.State) error {
						body := api.lastBody("organization")
						if body["mikrotik_password"] != "mt-secret" || body["snmpv3_auth_password"] != "auth-secret" {
							t.Errorf("update body secrets = %v, want mikrotik_password and snmpv3_auth_password", body)
						}
						return nil
					},
				),
			},
		},
	})
}
