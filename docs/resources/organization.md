---
page_title: "towerops_organization Resource - TowerOps"
description: |-
  Manages settings for the organization associated with the API token.
---

# towerops_organization (Resource)

Manages settings for the organization associated with the API token. Each token belongs to exactly one organization, so this resource updates settings and never creates or deletes an organization. Removing it from the configuration removes it from state only.

## Example Usage

```terraform
resource "towerops_organization" "main" {
  name              = "ACME Wireless"
  use_sites         = true
  temperature_units = "celsius"
  weather_units     = "metric"

  snmp_version          = "3"
  snmpv3_security_level = "authPriv"
  snmpv3_username       = "monitor"
  snmpv3_auth_protocol  = "SHA"
  snmpv3_auth_password  = var.snmpv3_auth_password
  snmpv3_priv_protocol  = "AES"
  snmpv3_priv_password  = var.snmpv3_priv_password

  mikrotik_enabled  = true
  mikrotik_username = "towerops"
  mikrotik_password = var.mikrotik_password

  default_agent_token_id = towerops_agent.office.id
}
```

## Schema

### Required

- `use_sites` (Boolean) - Whether devices are grouped under sites. When false, devices belong directly to the organization.

### Optional

Settings below keep their current server value when unset.

- `name` (String) - The organization name. Only organization owners can change it.
- `weather_units` (String) - `imperial` or `metric`.
- `temperature_units` (String) - `celsius` or `fahrenheit`.
- `snmp_version` (String) - Default SNMP version for devices: `1`, `2c`, or `3`.
- `snmp_port` (Number) - Default SNMP port.
- `snmp_transport` (String) - Default SNMP transport: `udp` or `tcp`.
- `snmpv3_security_level` (String) - Default SNMPv3 security level: `noAuthNoPriv`, `authNoPriv`, or `authPriv`.
- `snmpv3_username` (String) - Default SNMPv3 username.
- `snmpv3_auth_protocol` (String) - Default SNMPv3 authentication protocol.
- `snmpv3_priv_protocol` (String) - Default SNMPv3 privacy protocol.
- `mikrotik_enabled` (Boolean) - Whether MikroTik API polling is enabled by default.
- `mikrotik_username` (String) - Default MikroTik API username.
- `mikrotik_port` (Number) - Default MikroTik API port.
- `mikrotik_ssh_port` (Number) - Default MikroTik SSH port.
- `mikrotik_use_ssl` (Boolean) - Whether the MikroTik API connection uses TLS by default.
- `default_agent_token_id` (String) - Agent that polls devices with no site or device agent.

#### Write-Only Settings

The API accepts these but never returns them. Terraform retains the configured values in state and cannot detect out-of-band changes.

- `snmp_community` (String, Sensitive) - Default SNMP community string. Only organization owners can set it.
- `snmpv3_auth_password` (String, Sensitive) - Default SNMPv3 authentication password.
- `snmpv3_priv_password` (String, Sensitive) - Default SNMPv3 privacy password.
- `mikrotik_password` (String, Sensitive) - Default MikroTik API password.
- `default_escalation_policy_id` (String) - Escalation policy applied when no schedule matches.
- `alert_routing` (String) - How alerts are routed, for example `builtin`.

### Read-Only

- `id` (String) - The unique identifier of the organization.
- `slug` (String) - The URL-friendly slug of the organization.
- `subscription_plan` (String) - The organization's subscription plan.
- `snmp_community_set` (Boolean) - Whether the organization has an SNMP community string stored.
- `inserted_at` (String) - The timestamp when the organization was created.
- `updated_at` (String) - The timestamp when the organization was last modified.
