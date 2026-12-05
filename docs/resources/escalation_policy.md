---
page_title: "towerops_escalation_policy Resource - TowerOps"
description: |-
  Manages a TowerOps escalation policy.
---

# towerops_escalation_policy (Resource)

Manages a TowerOps escalation policy. Escalation policies define how alerts are routed through a series of notification rules when they are not acknowledged.

~> **Note:** Escalation rules and their targets are managed through separate nested endpoints (`POST /api/v1/escalation_policies/:id/rules` and `POST /api/v1/escalation_policies/:id/rules/:rule_id/targets`) that this provider does not expose yet. A policy created here has no rules until they are added in the TowerOps UI, and an alert routed to a policy without rules notifies nobody.

## Example Usage

### Basic Escalation Policy

```terraform
resource "towerops_escalation_policy" "default" {
  name = "Default Escalation"
}
```

### Escalation Policy with Custom Repeat Count

```terraform
resource "towerops_escalation_policy" "critical" {
  name         = "Critical Alerts"
  description  = "Escalation for P1 incidents"
  repeat_count = 5
}
```

### Routing Backhaul Alerts

```terraform
resource "towerops_escalation_policy" "backhaul" {
  name               = "Backhaul"
  routing_order      = 10
  minimum_severity   = 2
  ack_repage_minutes = 30
  device_roles       = ["backhaul"]
  site_ids           = [towerops_site.hilltop.id]
}
```

## Schema

### Required

- `name` (String) - The name of the escalation policy.

### Optional

- `description` (String) - A description of the escalation policy.
- `repeat_count` (Number) - Number of times to repeat the escalation cycle. The server default is `24`.
- `ack_repage_minutes` (Number) - Minutes after an acknowledgement before the alert pages again. Unset disables re-paging.
- `minimum_severity` (Number) - Lowest alert severity this policy routes: `1` or `2`. Unset routes every severity.
- `routing_order` (Number) - Evaluation order when several policies match an alert; lower runs first. The server default is `0`.
- `site_ids` (Set of String) - Sites whose alerts this policy routes. An empty set matches all sites.
- `device_roles` (Set of String) - Device roles whose alerts this policy routes. An empty set matches all roles.
- `alert_types` (Set of String) - Alert types this policy routes. An empty set matches all types.
- `check_types` (Set of String) - Check types whose alerts this policy routes. An empty set matches all types.
- `handoff_notifications_mode` (String) - When on-call handoff notifications are sent: `when_in_use_by_service`, `always`, or `never`. The API does not return this value; Terraform retains it in state.

Unset routing filters keep their current server value.

### Read-Only

- `id` (String) - The unique identifier of the escalation policy.
- `inserted_at` (String) - The timestamp when the escalation policy was created.

## Import

Escalation policies can be imported using their UUID:

```shell
terraform import towerops_escalation_policy.example 550e8400-e29b-41d4-a716-446655440000
```
