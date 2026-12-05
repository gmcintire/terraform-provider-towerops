---
page_title: "towerops_integration Resource - TowerOps"
description: |-
  Manages a TowerOps integration with third-party services.
---

# towerops_integration (Resource)

Manages a TowerOps integration with a third-party service such as Splynx, Sonar, PagerDuty, or a MikroTik webhook.

## Example Usage

### Splynx

```terraform
resource "towerops_integration" "splynx" {
  provider_type         = "splynx"
  api_key               = var.splynx_api_key
  api_secret            = var.splynx_api_secret
  api_url               = "https://isp.example.com"
  sync_interval_minutes = 60

  config = {
    write_back_notes = true
  }
}
```

### Sonar

```terraform
resource "towerops_integration" "sonar" {
  provider_type = "sonar"
  api_token     = var.sonar_api_token
  instance_url  = "https://example.sonar.software"
}
```

### MikroTik Webhook

```terraform
resource "towerops_integration" "mikrotik" {
  provider_type = "mikrotik"
  webhook_token = var.mikrotik_webhook_token
}
```

## Schema

### Required

- `provider_type` (String) - The integration provider: `preseem`, `gaiia`, `pagerduty`, `quo`, `sonar`, `splynx`, `visp`, `mikrotik`, `inbound_alerts`, `connectwise`, `halo`, `telnyx`, or `twilio`. An organization can have one integration per provider.

### Optional

- `enabled` (Boolean) - Whether the integration is enabled. Defaults to `true`.
- `sync_interval_minutes` (Number) - How often the integration syncs, in minutes. Unset uses the provider's default interval.
- `config` (Map of Boolean) - Provider-specific switches: `write_back_notes`, `include_identifiers`, `vendor_credit`, `import_adopt_names`. Merged over the stored switches. A key removed from config is set to `false`.

#### Credentials

The API never returns credentials. Terraform retains the configured values in state and cannot detect out-of-band changes. Removing a credential from config clears it on the server. Which keys a provider needs depends on its API.

- `api_key` (String, Sensitive) - Vendor API key.
- `api_secret` (String, Sensitive) - Vendor API secret, for key and secret providers such as Splynx.
- `api_token` (String, Sensitive) - Vendor API token, for token providers such as Sonar.
- `client_id` (String) - OAuth client ID, for client-credentials providers such as Halo.
- `client_secret` (String, Sensitive) - OAuth client secret, for client-credentials providers such as Halo.
- `api_url` (String) - Vendor API base URL.
- `instance_url` (String) - Vendor instance URL, for providers that name it `instance_url`.
- `webhook_token` (String, Sensitive) - Shared secret a MikroTik router presents in the `X-TowerOps-Token` header.
- `webhook_key` (String, Sensitive) - Inbound webhook signing key.

### Read-Only

- `id` (String) - The unique identifier of the integration.
- `last_synced_at` (String) - The timestamp of the integration's last sync attempt. Null until the integration has synced.
- `last_sync_status` (String) - The outcome of the integration's last sync attempt.
- `last_sync_message` (String) - Detail reported by the integration's last sync attempt, such as an upstream error.
- `inserted_at` (String) - The timestamp when the integration was created.
- `updated_at` (String) - The timestamp when the integration was last modified.

## Import

Integrations can be imported using their UUID:

```shell
terraform import towerops_integration.example 550e8400-e29b-41d4-a716-446655440000
```
