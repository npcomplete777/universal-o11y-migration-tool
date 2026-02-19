package config

import (
	"bufio"
	"os"
	"strings"
)

// Config holds all configuration for the migration service.
type Config struct {
	Port              string
	KibanaMCPBinary   string
	Dash0MCPBinary    string
	KibanaURL         string
	Dash0AuthToken    string
	Dash0Region       string
	Dash0Dataset      string
	Dash0MCPProfile   string
	Dash0MCPConfigDir string
}

// Load reads configuration from .env file (if present) and environment variables.
func Load() *Config {
	loadDotEnv(".env")

	return &Config{
		Port:              getEnv("PORT", "8081"),
		KibanaMCPBinary:   getEnv("KIBANA_MCP_BINARY", "/Users/aaronjacobs/mcp/bin/kibana-mcp"),
		Dash0MCPBinary:    getEnv("DASH0_MCP_BINARY", "/Users/aaronjacobs/mcp/bin/dash0-mcp"),
		KibanaURL:         getEnv("KIBANA_URL", "http://localhost:5601"),
		Dash0AuthToken:    getEnv("DASH0_AUTH_TOKEN", ""),
		Dash0Region:       getEnv("DASH0_REGION", "us-west-2"),
		Dash0Dataset:      getEnv("DASH0_DATASET", "default"),
		Dash0MCPProfile:   getEnv("DASH0_MCP_PROFILE", "full"),
		Dash0MCPConfigDir: getEnv("DASH0_MCP_CONFIG_DIR", "/Users/aaronjacobs/mcp/src/domains/observability/dash0-mcp-server/config"),
	}
}

// KibanaEnv returns the environment variables needed by the Kibana MCP binary.
func (c *Config) KibanaEnv() map[string]string {
	return map[string]string{
		"KIBANA_URL": c.KibanaURL,
	}
}

// Dash0Env returns the environment variables needed by the Dash0 MCP binary.
func (c *Config) Dash0Env() map[string]string {
	return map[string]string{
		"DASH0_AUTH_TOKEN":     c.Dash0AuthToken,
		"DASH0_REGION":         c.Dash0Region,
		"DASH0_DATASET":        c.Dash0Dataset,
		"DASH0_MCP_PROFILE":    c.Dash0MCPProfile,
		"DASH0_MCP_CONFIG_DIR": c.Dash0MCPConfigDir,
	}
}

// loadDotEnv reads a .env file and sets any variables not already in the environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // .env not found, that's fine
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		// Only set if not already in environment (env vars take precedence)
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
