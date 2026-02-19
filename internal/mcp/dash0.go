package mcp

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// Dash0Client wraps an MCP client with typed Dash0 operations.
type Dash0Client struct {
	client *Client
}

func NewDash0Client(client *Client) *Dash0Client {
	return &Dash0Client{client: client}
}

// ListDashboards returns all Dash0 dashboards.
func (d *Dash0Client) ListDashboards() ([]map[string]interface{}, error) {
	result, err := d.client.CallTool("dash0_dashboards_list", nil)
	if err != nil {
		return nil, err
	}

	var items []map[string]interface{}
	if err := json.Unmarshal(result, &items); err != nil {
		return nil, fmt.Errorf("parsing dashboard list: %w", err)
	}
	return items, nil
}

// GetDashboard returns a full Dash0 dashboard by origin/ID.
func (d *Dash0Client) GetDashboard(originOrID string) (*model.PersesDashboard, error) {
	if originOrID == "" {
		return nil, fmt.Errorf("origin_or_id is empty")
	}

	result, err := d.client.CallTool("dash0_dashboards_get", map[string]interface{}{
		"origin_or_id": originOrID,
	})
	if err != nil {
		return nil, err
	}

	var dashboard model.PersesDashboard
	if err := json.Unmarshal(result, &dashboard); err != nil {
		return nil, fmt.Errorf("parsing dashboard: %w", err)
	}
	return &dashboard, nil
}

// CreateDashboard creates a dashboard in Dash0.
// CRITICAL: The create API silently drops layouts. Must follow with UpdateDashboard.
func (d *Dash0Client) CreateDashboard(crd model.PersesDashboard) (string, error) {
	body, err := json.Marshal(crd)
	if err != nil {
		return "", fmt.Errorf("marshal dashboard: %w", err)
	}

	var bodyMap map[string]interface{}
	json.Unmarshal(body, &bodyMap)

	result, err := d.client.CallTool("dash0_dashboards_create", map[string]interface{}{
		"body": bodyMap,
	})
	if err != nil {
		return "", err
	}

	return extractDash0ID(result, "dashboard")
}

// UpdateDashboard updates a Dash0 dashboard (required after create to persist layouts).
func (d *Dash0Client) UpdateDashboard(originOrID string, crd model.PersesDashboard) error {
	if originOrID == "" {
		return fmt.Errorf("origin_or_id is empty, cannot update")
	}

	body, err := json.Marshal(crd)
	if err != nil {
		return fmt.Errorf("marshal dashboard: %w", err)
	}

	var bodyMap map[string]interface{}
	json.Unmarshal(body, &bodyMap)

	_, err = d.client.CallTool("dash0_dashboards_update", map[string]interface{}{
		"origin_or_id": originOrID,
		"body":         bodyMap,
	})
	return err
}

// ListCheckRules returns all Dash0 check rules.
func (d *Dash0Client) ListCheckRules() ([]map[string]interface{}, error) {
	result, err := d.client.CallTool("dash0_alerting_check_rules_list", nil)
	if err != nil {
		return nil, err
	}

	var items []map[string]interface{}
	if err := json.Unmarshal(result, &items); err != nil {
		return nil, fmt.Errorf("parsing check rules list: %w", err)
	}
	return items, nil
}

// GetCheckRule returns a full check rule by origin/ID.
func (d *Dash0Client) GetCheckRule(originOrID string) (*model.Dash0CheckRule, error) {
	if originOrID == "" {
		return nil, fmt.Errorf("origin_or_id is empty")
	}

	result, err := d.client.CallTool("dash0_alerting_check_rules_get", map[string]interface{}{
		"origin_or_id": originOrID,
	})
	if err != nil {
		return nil, err
	}

	var rule model.Dash0CheckRule
	if err := json.Unmarshal(result, &rule); err != nil {
		return nil, fmt.Errorf("parsing check rule: %w", err)
	}
	return &rule, nil
}

// CreateCheckRule creates a check rule in Dash0.
func (d *Dash0Client) CreateCheckRule(rule model.Dash0CheckRule) (string, error) {
	body, err := json.Marshal(rule)
	if err != nil {
		return "", fmt.Errorf("marshal check rule: %w", err)
	}

	var bodyMap map[string]interface{}
	json.Unmarshal(body, &bodyMap)

	result, err := d.client.CallTool("dash0_alerting_check_rules_create", map[string]interface{}{
		"body": bodyMap,
	})
	if err != nil {
		return "", err
	}

	return extractDash0ID(result, "check rule")
}

// extractDash0ID extracts the ID from a Dash0 API create response.
// The response is the full resource JSON. The ID is in:
//   - metadata.dash0Extensions.id  (e.g. "api-f2e8cd19-...")
//   - metadata.name                (e.g. "otel-service-overview")
//   - origin (top-level field, if present)
func extractDash0ID(result json.RawMessage, resourceType string) (string, error) {
	var resp map[string]interface{}
	if err := json.Unmarshal(result, &resp); err != nil {
		return "", fmt.Errorf("parsing %s create response: %w", resourceType, err)
	}

	// Try top-level origin field
	if origin, ok := resp["origin"].(string); ok && origin != "" {
		log.Printf("[Dash0] %s created, origin=%s", resourceType, origin)
		return origin, nil
	}

	// Try metadata.dash0Extensions.id
	if metadata, ok := resp["metadata"].(map[string]interface{}); ok {
		if exts, ok := metadata["dash0Extensions"].(map[string]interface{}); ok {
			if id, ok := exts["id"].(string); ok && id != "" {
				log.Printf("[Dash0] %s created, id=%s", resourceType, id)
				return id, nil
			}
		}
		// Try metadata.name as fallback
		if name, ok := metadata["name"].(string); ok && name != "" {
			log.Printf("[Dash0] %s created, name=%s (used as ID)", resourceType, name)
			return name, nil
		}
	}

	// Try top-level id
	if id, ok := resp["id"].(string); ok && id != "" {
		log.Printf("[Dash0] %s created, id=%s", resourceType, id)
		return id, nil
	}

	return "", fmt.Errorf("no ID found in %s create response", resourceType)
}

// QuerySpans queries spans from Dash0 for validation.
func (d *Dash0Client) QuerySpans(serviceName string, limit int) (json.RawMessage, error) {
	args := map[string]interface{}{
		"limit": float64(limit),
	}
	if serviceName != "" {
		args["service_name"] = serviceName
	}
	return d.client.CallTool("dash0_spans_query", args)
}

// QueryLogs queries logs from Dash0 for validation.
func (d *Dash0Client) QueryLogs(serviceName string, limit int) (json.RawMessage, error) {
	args := map[string]interface{}{
		"limit": float64(limit),
	}
	if serviceName != "" {
		args["service_name"] = serviceName
	}
	return d.client.CallTool("dash0_logs_query", args)
}
