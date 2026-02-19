package mcp

import (
	"encoding/json"
	"fmt"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// KibanaClient wraps an MCP client with typed Kibana operations.
type KibanaClient struct {
	client *Client
}

func NewKibanaClient(client *Client) *KibanaClient {
	return &KibanaClient{client: client}
}

// ListDashboards returns all Kibana dashboards.
func (k *KibanaClient) ListDashboards() ([]model.KibanaDashboardListItem, error) {
	result, err := k.client.CallTool("kibana_dashboards_list", nil)
	if err != nil {
		return nil, err
	}

	var items []model.KibanaDashboardListItem
	if err := json.Unmarshal(result, &items); err != nil {
		// The MCP tool may return a wrapper object
		var wrapper struct {
			SavedObjects []struct {
				ID         string `json:"id"`
				UpdatedAt  string `json:"updated_at"`
				Attributes struct {
					Title      string `json:"title"`
					PanelsJSON string `json:"panelsJSON"`
				} `json:"attributes"`
			} `json:"saved_objects"`
		}
		if err2 := json.Unmarshal(result, &wrapper); err2 == nil {
			for _, so := range wrapper.SavedObjects {
				panelCount := 0
				if so.Attributes.PanelsJSON != "" {
					var panels []json.RawMessage
					if err3 := json.Unmarshal([]byte(so.Attributes.PanelsJSON), &panels); err3 == nil {
						panelCount = len(panels)
					}
				}
				items = append(items, model.KibanaDashboardListItem{
					ID:         so.ID,
					Title:      so.Attributes.Title,
					PanelCount: panelCount,
					UpdatedAt:  so.UpdatedAt,
				})
			}
			return items, nil
		}
		return nil, fmt.Errorf("parsing dashboard list: %w", err)
	}
	return items, nil
}

// GetDashboard returns the full dashboard definition.
func (k *KibanaClient) GetDashboard(id string) (*model.KibanaDashboard, error) {
	result, err := k.client.CallTool("kibana_dashboard_get", map[string]interface{}{
		"id": id,
	})
	if err != nil {
		return nil, err
	}

	var dashboard model.KibanaDashboard
	if err := json.Unmarshal(result, &dashboard); err != nil {
		return nil, fmt.Errorf("parsing dashboard: %w", err)
	}
	dashboard.ID = id
	return &dashboard, nil
}

// GetDataView returns a data view definition.
func (k *KibanaClient) GetDataView(id string) (*model.KibanaDataView, error) {
	result, err := k.client.CallTool("kibana_data_view_get", map[string]interface{}{
		"id": id,
	})
	if err != nil {
		return nil, err
	}

	var dv model.KibanaDataView
	if err := json.Unmarshal(result, &dv); err != nil {
		return nil, fmt.Errorf("parsing data view: %w", err)
	}
	return &dv, nil
}

// FindRules lists all Kibana alert rules.
func (k *KibanaClient) FindRules() ([]model.KibanaAlertRule, error) {
	result, err := k.client.CallTool("kibana_rules_find", map[string]interface{}{
		"per_page": float64(100),
	})
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Data []model.KibanaAlertRule `json:"data"`
	}
	if err := json.Unmarshal(result, &wrapper); err != nil {
		// Try direct array
		var rules []model.KibanaAlertRule
		if err2 := json.Unmarshal(result, &rules); err2 != nil {
			return nil, fmt.Errorf("parsing rules: %w", err)
		}
		return rules, nil
	}
	return wrapper.Data, nil
}

// GetRule returns the full alert rule definition.
func (k *KibanaClient) GetRule(id string) (*model.KibanaAlertRule, error) {
	result, err := k.client.CallTool("kibana_rule_get", map[string]interface{}{
		"id": id,
	})
	if err != nil {
		return nil, err
	}

	var rule model.KibanaAlertRule
	if err := json.Unmarshal(result, &rule); err != nil {
		return nil, fmt.Errorf("parsing rule: %w", err)
	}
	return &rule, nil
}

// CreateDashboard creates a dashboard in Kibana (for reverse migration).
func (k *KibanaClient) CreateDashboard(attrs map[string]interface{}, refs []interface{}) (string, error) {
	result, err := k.client.CallTool("kibana_dashboard_create", map[string]interface{}{
		"attributes": attrs,
		"references": refs,
	})
	if err != nil {
		return "", err
	}

	var resp struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return "", fmt.Errorf("parsing create response: %w", err)
	}
	return resp.ID, nil
}

// CreateRule creates an alert rule in Kibana (for reverse migration).
func (k *KibanaClient) CreateRule(rule model.KibanaAlertRule) (string, error) {
	result, err := k.client.CallTool("kibana_rule_create", map[string]interface{}{
		"name":         rule.Name,
		"rule_type_id": rule.RuleTypeID,
		"consumer":     "alerts",
		"schedule":     map[string]interface{}{"interval": rule.Schedule.Interval},
		"params":       json.RawMessage(rule.Params),
		"tags":         rule.Tags,
		"enabled":      rule.Enabled,
	})
	if err != nil {
		return "", err
	}

	var resp struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return "", fmt.Errorf("parsing create response: %w", err)
	}
	return resp.ID, nil
}
