package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// ErrNotFound is returned when a resource is not found (404).
var ErrNotFound = errors.New("resource not found")

const defaultBaseURL = "https://towerops.net"

// Client is the TowerOps API client.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// NewClient creates a new TowerOps API client.
func NewClient(token, baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Site represents a TowerOps site.
//
// SnmpCommunity is write-only: the API accepts it on create and update but
// never returns it, reporting SNMPCommunitySet instead.
//
// Config-only fields have no `omitempty`: a nil pointer serializes as null,
// which clears the field when Terraform config drops it. Optional+Computed
// fields keep `omitempty` so an unset value leaves the server's value alone.
type Site struct {
	ID               string   `json:"id,omitempty"`
	Name             string   `json:"name"`
	Description      *string  `json:"description"`
	Location         *string  `json:"location"`
	Address          *string  `json:"address"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	ContactName      *string  `json:"contact_name"`
	ContactPhone     *string  `json:"contact_phone"`
	AccessNotes      *string  `json:"access_notes"`
	GateCode         *string  `json:"gate_code"`
	PowerFeed        *string  `json:"power_feed"`
	Landlord         *string  `json:"landlord"`
	CircuitID        *string  `json:"circuit_id"`
	DisplayOrder     *int     `json:"display_order,omitempty"`
	SNMPCommunity    *string  `json:"snmp_community,omitempty"`
	SNMPCommunitySet bool     `json:"snmp_community_set,omitempty"`
	SNMPVersion      *string  `json:"snmp_version,omitempty"`
	SNMPPort         *int     `json:"snmp_port,omitempty"`
	SNMPTransport    *string  `json:"snmp_transport,omitempty"`
	AgentTokenID     *string  `json:"agent_token_id,omitempty"`
	ParentSiteID     *string  `json:"parent_site_id"`
	OrganizationID   string   `json:"organization_id,omitempty"`
	InsertedAt       string   `json:"inserted_at,omitempty"`
}

// Device represents a TowerOps device.
//
// The SNMPv3 passwords are write-only; the API reports whether each is set
// through SNMPv3AuthPasswordSet and SNMPv3PrivPasswordSet. The SNMP
// community is write-only too.
//
// Description and the lifecycle dates have no `omitempty`, so removing them
// from config sends null and clears them.
type Device struct {
	ID                   string  `json:"id,omitempty"`
	SiteID               *string `json:"site_id,omitempty"`
	OrganizationID       *string `json:"organization_id,omitempty"`
	Name                 *string `json:"name,omitempty"`
	IPAddress            string  `json:"ip_address"`
	Description          *string `json:"description"`
	MonitoringEnabled    *bool   `json:"monitoring_enabled,omitempty"`
	SNMPEnabled          *bool   `json:"snmp_enabled,omitempty"`
	SNMPVersion          *string `json:"snmp_version,omitempty"`
	SNMPPort             *int    `json:"snmp_port,omitempty"`
	SNMPTransport        *string `json:"snmp_transport,omitempty"`
	SNMPCommunity        *string `json:"snmp_community,omitempty"`
	CheckIntervalSeconds *int    `json:"check_interval_seconds,omitempty"`
	PingIntervalSeconds  *int    `json:"ping_interval_seconds,omitempty"`
	PurchasedOn          *string `json:"purchased_on"`
	WarrantyExpiresOn    *string `json:"warranty_expires_on"`
	EOLOn                *string `json:"eol_on"`
	DeviceRole           *string `json:"device_role,omitempty"`
	EscalationPolicyID   *string `json:"escalation_policy_id,omitempty"`
	// SNMPv3 fields
	SNMPv3SecurityLevel   *string `json:"snmpv3_security_level,omitempty"`
	SNMPv3Username        *string `json:"snmpv3_username,omitempty"`
	SNMPv3AuthProtocol    *string `json:"snmpv3_auth_protocol,omitempty"`
	SNMPv3AuthPassword    *string `json:"snmpv3_auth_password,omitempty"`
	SNMPv3AuthPasswordSet bool    `json:"snmpv3_auth_password_set,omitempty"`
	SNMPv3PrivProtocol    *string `json:"snmpv3_priv_protocol,omitempty"`
	SNMPv3PrivPassword    *string `json:"snmpv3_priv_password,omitempty"`
	SNMPv3PrivPasswordSet bool    `json:"snmpv3_priv_password_set,omitempty"`
	InsertedAt            string  `json:"inserted_at,omitempty"`
}

// Organization represents a TowerOps organization.
//
// SnmpCommunity and the SNMPv3/MikroTik passwords are write-only. The API
// reports only SNMPCommunitySet on read.
type Organization struct {
	ID                  string  `json:"id,omitempty"`
	Name                string  `json:"name,omitempty"`
	Slug                string  `json:"slug,omitempty"`
	SubscriptionPlan    string  `json:"subscription_plan,omitempty"`
	UseSites            bool    `json:"use_sites"`
	SnmpCommunity       string  `json:"snmp_community,omitempty"`
	SNMPCommunitySet    bool    `json:"snmp_community_set,omitempty"`
	SNMPVersion         *string `json:"snmp_version,omitempty"`
	SNMPPort            *int    `json:"snmp_port,omitempty"`
	SNMPTransport       *string `json:"snmp_transport,omitempty"`
	SNMPv3SecurityLevel *string `json:"snmpv3_security_level,omitempty"`
	SNMPv3Username      *string `json:"snmpv3_username,omitempty"`
	SNMPv3AuthProtocol  *string `json:"snmpv3_auth_protocol,omitempty"`
	SNMPv3AuthPassword  *string `json:"snmpv3_auth_password,omitempty"`
	SNMPv3PrivProtocol  *string `json:"snmpv3_priv_protocol,omitempty"`
	SNMPv3PrivPassword  *string `json:"snmpv3_priv_password,omitempty"`
	MikrotikEnabled     *bool   `json:"mikrotik_enabled,omitempty"`
	MikrotikUsername    *string `json:"mikrotik_username,omitempty"`
	MikrotikPassword    *string `json:"mikrotik_password,omitempty"`
	MikrotikPort        *int    `json:"mikrotik_port,omitempty"`
	MikrotikSSHPort     *int    `json:"mikrotik_ssh_port,omitempty"`
	MikrotikUseSSL      *bool   `json:"mikrotik_use_ssl,omitempty"`
	DefaultAgentTokenID *string `json:"default_agent_token_id,omitempty"`
	WeatherUnits        *string `json:"weather_units,omitempty"`
	TemperatureUnits    *string `json:"temperature_units,omitempty"`
	// Write-only: accepted on update, never returned.
	AlertRouting              *string `json:"alert_routing,omitempty"`
	DefaultEscalationPolicyID *string `json:"default_escalation_policy_id,omitempty"`
	InsertedAt                string  `json:"inserted_at,omitempty"`
	UpdatedAt                 string  `json:"updated_at,omitempty"`
}

// APIError is the /api/v1 error envelope:
//
//	{"error": {"code": "...", "message": "...", "details": {"fields": {...}}}}
//
// Code is one of the stable machine-readable codes the API publishes:
// authentication_required, invalid_token, forbidden, insufficient_scope,
// not_found, bad_request, validation_error, conflict, upstream_error,
// timeout, rate_limited, internal_error.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Fields     map[string][]string
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "API error (%d", e.StatusCode)
	if e.Code != "" {
		fmt.Fprintf(&b, " %s", e.Code)
	}
	b.WriteString("): ")
	b.WriteString(e.Message)

	if len(e.Fields) > 0 {
		names := make([]string, 0, len(e.Fields))
		for name := range e.Fields {
			names = append(names, name)
		}
		sort.Strings(names)

		b.WriteString(" (")
		for i, name := range names {
			if i > 0 {
				b.WriteString("; ")
			}
			fmt.Fprintf(&b, "%s: %s", name, strings.Join(e.Fields[name], ", "))
		}
		b.WriteString(")")
	}

	return b.String()
}

// errorEnvelope mirrors the wire format of an /api/v1 failure.
type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Details struct {
			Fields map[string][]string `json:"fields"`
		} `json:"details"`
	} `json:"error"`
}

// parseAPIError turns a failure body into an *APIError. A body that does not
// carry the envelope still produces an error rather than being swallowed: the
// raw payload becomes the message so the operator sees something actionable.
func parseAPIError(status int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: status}

	var env errorEnvelope
	if err := json.Unmarshal(body, &env); err == nil && env.Error.Message != "" {
		apiErr.Code = env.Error.Code
		apiErr.Message = env.Error.Message
		apiErr.Fields = env.Error.Details.Fields
		return apiErr
	}

	apiErr.Message = strings.TrimSpace(string(body))
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(status)
	}
	return apiErr
}

// decodeData unwraps the `{"data": ...}` success envelope every /api/v1
// endpoint returns.
func decodeData[T any](body []byte) (*T, error) {
	var envelope struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	return &envelope.Data, nil
}

func (c *Client) doRequest(method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		apiErr := parseAPIError(resp.StatusCode, respBody)
		if resp.StatusCode == http.StatusNotFound || apiErr.Code == "not_found" {
			return nil, ErrNotFound
		}
		return nil, apiErr
	}

	return respBody, nil
}

// CreateSite creates a new site.
func (c *Client) CreateSite(site Site) (*Site, error) {
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/sites", map[string]Site{"site": site})
	if err != nil {
		return nil, err
	}
	return decodeData[Site](respBody)
}

// GetSite retrieves a site by ID.
func (c *Client) GetSite(id string) (*Site, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/sites/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[Site](respBody)
}

// UpdateSite updates an existing site.
func (c *Client) UpdateSite(id string, site Site) (*Site, error) {
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/sites/"+id, map[string]Site{"site": site})
	if err != nil {
		return nil, err
	}
	return decodeData[Site](respBody)
}

// DeleteSite deletes a site.
func (c *Client) DeleteSite(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/sites/"+id, nil)
	return err
}

// CreateDevice creates a new device.
func (c *Client) CreateDevice(device Device) (*Device, error) {
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/devices", map[string]Device{"device": device})
	if err != nil {
		return nil, err
	}
	return decodeData[Device](respBody)
}

// GetDevice retrieves a device by ID.
func (c *Client) GetDevice(id string) (*Device, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/devices/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[Device](respBody)
}

// UpdateDevice updates an existing device.
func (c *Client) UpdateDevice(id string, device Device) (*Device, error) {
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/devices/"+id, map[string]Device{"device": device})
	if err != nil {
		return nil, err
	}
	return decodeData[Device](respBody)
}

// DeleteDevice deletes a device.
func (c *Client) DeleteDevice(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/devices/"+id, nil)
	return err
}

// OnCallSchedule represents a TowerOps on-call schedule.
type OnCallSchedule struct {
	ID          string  `json:"id,omitempty"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Timezone    string  `json:"timezone"`
	InsertedAt  string  `json:"inserted_at,omitempty"`
}

// CreateSchedule creates a new on-call schedule.
func (c *Client) CreateSchedule(schedule OnCallSchedule) (*OnCallSchedule, error) {
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/schedules", map[string]OnCallSchedule{"schedule": schedule})
	if err != nil {
		return nil, err
	}
	return decodeData[OnCallSchedule](respBody)
}

// GetSchedule retrieves an on-call schedule by ID.
func (c *Client) GetSchedule(id string) (*OnCallSchedule, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/schedules/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[OnCallSchedule](respBody)
}

// UpdateSchedule updates an existing on-call schedule.
func (c *Client) UpdateSchedule(id string, schedule OnCallSchedule) (*OnCallSchedule, error) {
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/schedules/"+id, map[string]OnCallSchedule{"schedule": schedule})
	if err != nil {
		return nil, err
	}
	return decodeData[OnCallSchedule](respBody)
}

// DeleteSchedule deletes an on-call schedule.
func (c *Client) DeleteSchedule(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/schedules/"+id, nil)
	return err
}

// Description, ack_repage_minutes and minimum_severity have no
// `omitempty`, so removing them from config sends null and clears them.
// handoff_notifications_mode is write-only.
type EscalationPolicyAPI struct {
	ID                       string    `json:"id,omitempty"`
	Name                     string    `json:"name"`
	Description              *string   `json:"description"`
	RepeatCount              *int      `json:"repeat_count,omitempty"`
	AckRepageMinutes         *int      `json:"ack_repage_minutes"`
	MinimumSeverity          *int      `json:"minimum_severity"`
	RoutingOrder             *int      `json:"routing_order,omitempty"`
	SiteIDs                  *[]string `json:"site_ids,omitempty"`
	DeviceRoles              *[]string `json:"device_roles,omitempty"`
	AlertTypes               *[]string `json:"alert_types,omitempty"`
	CheckTypes               *[]string `json:"check_types,omitempty"`
	HandoffNotificationsMode *string   `json:"handoff_notifications_mode,omitempty"`
	InsertedAt               string    `json:"inserted_at,omitempty"`
}

// CreateEscalationPolicy creates a new escalation policy.
func (c *Client) CreateEscalationPolicy(policy EscalationPolicyAPI) (*EscalationPolicyAPI, error) {
	body := map[string]EscalationPolicyAPI{"escalation_policy": policy}
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/escalation_policies", body)
	if err != nil {
		return nil, err
	}
	return decodeData[EscalationPolicyAPI](respBody)
}

// GetEscalationPolicy retrieves an escalation policy by ID.
func (c *Client) GetEscalationPolicy(id string) (*EscalationPolicyAPI, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/escalation_policies/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[EscalationPolicyAPI](respBody)
}

// UpdateEscalationPolicy updates an existing escalation policy.
func (c *Client) UpdateEscalationPolicy(id string, policy EscalationPolicyAPI) (*EscalationPolicyAPI, error) {
	body := map[string]EscalationPolicyAPI{"escalation_policy": policy}
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/escalation_policies/"+id, body)
	if err != nil {
		return nil, err
	}
	return decodeData[EscalationPolicyAPI](respBody)
}

// DeleteEscalationPolicy deletes an escalation policy.
func (c *Client) DeleteEscalationPolicy(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/escalation_policies/"+id, nil)
	return err
}

// Agent represents a TowerOps agent token.
//
// Token is only ever populated on the create response; the API never returns
// it again.
type Agent struct {
	ID          string         `json:"id,omitempty"`
	Name        string         `json:"name"`
	Enabled     *bool          `json:"enabled,omitempty"`
	LastSeenAt  *string        `json:"last_seen_at,omitempty"`
	LastIP      *string        `json:"last_ip,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	DeviceCount *int           `json:"device_count,omitempty"`
	InsertedAt  string         `json:"inserted_at,omitempty"`
	Token       string         `json:"token,omitempty"`
}

// CreateAgent creates a new agent token.
//
// The name rides at the top level of the body, not under an "agent" key: the
// controller matches on `%{"name" => name}` and answers anything else with a
// 400 bad_request.
func (c *Client) CreateAgent(agent Agent) (*Agent, error) {
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/agents", map[string]string{"name": agent.Name})
	if err != nil {
		return nil, err
	}
	return decodeData[Agent](respBody)
}

// GetAgent retrieves an agent by ID.
func (c *Client) GetAgent(id string) (*Agent, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/agents/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[Agent](respBody)
}

// DeleteAgent deletes an agent.
func (c *Client) DeleteAgent(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/agents/"+id, nil)
	return err
}

// Integration represents a TowerOps integration.
type Integration struct {
	ID                  string  `json:"id,omitempty"`
	Provider            string  `json:"provider"`
	Enabled             *bool   `json:"enabled,omitempty"`
	SyncIntervalMinutes *int    `json:"sync_interval_minutes,omitempty"`
	LastSyncedAt        *string `json:"last_synced_at,omitempty"`
	LastSyncStatus      *string `json:"last_sync_status,omitempty"`
	LastSyncMessage     *string `json:"last_sync_message,omitempty"`
	InsertedAt          string  `json:"inserted_at,omitempty"`
	UpdatedAt           string  `json:"updated_at,omitempty"`
}

// integrationRequest is the create and update body for an integration.
//
// integrationWithCredentials is the create/update request body. The API
// reads vendor credentials as top-level keys and never returns them, so
// each one is omitted when nil to keep the stored secret. Credentials named
// in Clear are sent as explicit null, which the API reads as "delete".
type integrationWithCredentials struct {
	Provider            string          `json:"provider"`
	Enabled             *bool           `json:"enabled,omitempty"`
	SyncIntervalMinutes *int            `json:"sync_interval_minutes,omitempty"`
	APIKey              *string         `json:"api_key,omitempty"`
	APISecret           *string         `json:"api_secret,omitempty"`
	APIToken            *string         `json:"api_token,omitempty"`
	ClientID            *string         `json:"client_id,omitempty"`
	ClientSecret        *string         `json:"client_secret,omitempty"`
	APIURL              *string         `json:"api_url,omitempty"`
	InstanceURL         *string         `json:"instance_url,omitempty"`
	WebhookToken        *string         `json:"webhook_token,omitempty"`
	WebhookKey          *string         `json:"webhook_key,omitempty"`
	Config              map[string]bool `json:"config,omitempty"`
	Clear               []string        `json:"-"`
}

// MarshalJSON adds an explicit null for each credential in Clear.
func (i integrationWithCredentials) MarshalJSON() ([]byte, error) {
	type plain integrationWithCredentials
	raw, err := json.Marshal(plain(i))
	if err != nil || len(i.Clear) == 0 {
		return raw, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	for _, key := range i.Clear {
		fields[key] = json.RawMessage("null")
	}
	return json.Marshal(fields)
}

// CreateIntegration creates a new integration.
func (c *Client) CreateIntegration(integration integrationWithCredentials) (*Integration, error) {
	body := map[string]integrationWithCredentials{"integration": integration}
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/integrations", body)
	if err != nil {
		return nil, err
	}
	return decodeData[Integration](respBody)
}

// GetIntegration retrieves an integration by ID.
func (c *Client) GetIntegration(id string) (*Integration, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/integrations/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[Integration](respBody)
}

// UpdateIntegration updates an existing integration.
func (c *Client) UpdateIntegration(id string, integration integrationWithCredentials) (*Integration, error) {
	body := map[string]integrationWithCredentials{"integration": integration}
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/integrations/"+id, body)
	if err != nil {
		return nil, err
	}
	return decodeData[Integration](respBody)
}

// DeleteIntegration deletes an integration.
func (c *Client) DeleteIntegration(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/integrations/"+id, nil)
	return err
}

// Reason, recurrence_rule and public_title have no `omitempty`, so
// removing them from config sends null and clears them.
type MaintenanceWindowAPI struct {
	ID                   string  `json:"id,omitempty"`
	Name                 string  `json:"name"`
	Reason               *string `json:"reason"`
	StartsAt             string  `json:"starts_at"`
	EndsAt               string  `json:"ends_at"`
	Recurring            *bool   `json:"recurring,omitempty"`
	RecurrenceRule       *string `json:"recurrence_rule"`
	Timezone             *string `json:"timezone,omitempty"`
	SuppressAlerts       *bool   `json:"suppress_alerts,omitempty"`
	ExcludeFromUptime    *bool   `json:"exclude_from_uptime,omitempty"`
	AnnounceOnStatusPage *bool   `json:"announce_on_status_page,omitempty"`
	PublicTitle          *string `json:"public_title"`
	SiteID               *string `json:"site_id,omitempty"`
	DeviceID             *string `json:"device_id,omitempty"`
	InsertedAt           string  `json:"inserted_at,omitempty"`
}

// CreateMaintenanceWindow creates a new maintenance window.
func (c *Client) CreateMaintenanceWindow(window MaintenanceWindowAPI) (*MaintenanceWindowAPI, error) {
	body := map[string]MaintenanceWindowAPI{"maintenance_window": window}
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/maintenance_windows", body)
	if err != nil {
		return nil, err
	}
	return decodeData[MaintenanceWindowAPI](respBody)
}

// GetMaintenanceWindow retrieves a maintenance window by ID.
func (c *Client) GetMaintenanceWindow(id string) (*MaintenanceWindowAPI, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/maintenance_windows/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[MaintenanceWindowAPI](respBody)
}

// UpdateMaintenanceWindow updates an existing maintenance window.
func (c *Client) UpdateMaintenanceWindow(id string, window MaintenanceWindowAPI) (*MaintenanceWindowAPI, error) {
	body := map[string]MaintenanceWindowAPI{"maintenance_window": window}
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/maintenance_windows/"+id, body)
	if err != nil {
		return nil, err
	}
	return decodeData[MaintenanceWindowAPI](respBody)
}

// DeleteMaintenanceWindow deletes a maintenance window.
func (c *Client) DeleteMaintenanceWindow(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/maintenance_windows/"+id, nil)
	return err
}

// Check represents a TowerOps service check.
type Check struct {
	ID                   string         `json:"id,omitempty"`
	Name                 string         `json:"name"`
	CheckType            string         `json:"check_type"`
	Description          *string        `json:"description,omitempty"`
	Enabled              *bool          `json:"enabled,omitempty"`
	Alerting             *bool          `json:"alerting,omitempty"`
	DeviceID             *string        `json:"device_id,omitempty"`
	AgentTokenID         *string        `json:"agent_token_id,omitempty"`
	IntervalSeconds      *int           `json:"interval_seconds,omitempty"`
	TimeoutMs            *int           `json:"timeout_ms,omitempty"`
	RetryIntervalSeconds *int           `json:"retry_interval_seconds,omitempty"`
	MaxCheckAttempts     *int           `json:"max_check_attempts,omitempty"`
	Config               map[string]any `json:"config"`
	CurrentState         *int           `json:"current_state,omitempty"`
	CurrentStateType     *string        `json:"current_state_type,omitempty"`
	LastCheckAt          *string        `json:"last_check_at,omitempty"`
	InsertedAt           string         `json:"inserted_at,omitempty"`
}

// CreateCheck creates a new service check.
func (c *Client) CreateCheck(check Check) (*Check, error) {
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/checks", map[string]Check{"check": check})
	if err != nil {
		return nil, err
	}
	return decodeData[Check](respBody)
}

// GetCheck retrieves a check by ID.
func (c *Client) GetCheck(id string) (*Check, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/checks/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[Check](respBody)
}

// UpdateCheck updates an existing check.
func (c *Client) UpdateCheck(id string, check Check) (*Check, error) {
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/checks/"+id, map[string]Check{"check": check})
	if err != nil {
		return nil, err
	}
	return decodeData[Check](respBody)
}

// DeleteCheck deletes a check.
func (c *Client) DeleteCheck(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/checks/"+id, nil)
	return err
}

// WebhookEndpoint represents an outbound webhook subscription.
//
// Secret is write-only: the API returns it exactly once, on the create
// response, and omits it from every later read.
type WebhookEndpoint struct {
	ID                  string   `json:"id,omitempty"`
	Name                *string  `json:"name,omitempty"`
	URL                 string   `json:"url"`
	Secret              *string  `json:"secret,omitempty"`
	Events              []string `json:"events"`
	Active              *bool    `json:"active,omitempty"`
	ConsecutiveFailures *int     `json:"consecutive_failures,omitempty"`
	LastDeliveryAt      *string  `json:"last_delivery_at,omitempty"`
	LastDeliveryStatus  *string  `json:"last_delivery_status,omitempty"`
	CreatedAt           string   `json:"created_at,omitempty"`
}

// CreateWebhookEndpoint registers an outbound webhook endpoint.
func (c *Client) CreateWebhookEndpoint(endpoint WebhookEndpoint) (*WebhookEndpoint, error) {
	body := map[string]WebhookEndpoint{"webhook_endpoint": endpoint}
	respBody, err := c.doRequest(http.MethodPost, "/api/v1/webhook_endpoints", body)
	if err != nil {
		return nil, err
	}
	return decodeData[WebhookEndpoint](respBody)
}

// GetWebhookEndpoint retrieves a webhook endpoint by ID.
func (c *Client) GetWebhookEndpoint(id string) (*WebhookEndpoint, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/webhook_endpoints/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeData[WebhookEndpoint](respBody)
}

// UpdateWebhookEndpoint updates a webhook endpoint.
func (c *Client) UpdateWebhookEndpoint(id string, endpoint WebhookEndpoint) (*WebhookEndpoint, error) {
	body := map[string]WebhookEndpoint{"webhook_endpoint": endpoint}
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/webhook_endpoints/"+id, body)
	if err != nil {
		return nil, err
	}
	return decodeData[WebhookEndpoint](respBody)
}

// DeleteWebhookEndpoint deletes a webhook endpoint.
func (c *Client) DeleteWebhookEndpoint(id string) error {
	_, err := c.doRequest(http.MethodDelete, "/api/v1/webhook_endpoints/"+id, nil)
	return err
}

// GetOrganization retrieves the current organization settings.
func (c *Client) GetOrganization() (*Organization, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/v1/organization", nil)
	if err != nil {
		return nil, err
	}
	return decodeData[Organization](respBody)
}

// UpdateOrganization updates the current organization settings.
func (c *Client) UpdateOrganization(org Organization) (*Organization, error) {
	body := map[string]Organization{"organization": org}
	respBody, err := c.doRequest(http.MethodPatch, "/api/v1/organization", body)
	if err != nil {
		return nil, err
	}
	return decodeData[Organization](respBody)
}
