package teamsconnector

import (
	_ "embed"

	up "go.mau.fi/util/configupgrade"
)

//go:embed example-config.yaml
var ExampleConfig string

type Config struct {
	TenantID            string   `yaml:"tenant_id"`
	ClientID            string   `yaml:"client_id"`
	ClientSecret        string   `yaml:"client_secret"`
	DefaultChatID       string   `yaml:"default_chat_id"`
	GraphBaseURL        string   `yaml:"graph_base_url"`
	PollIntervalSeconds int      `yaml:"poll_interval_seconds"`
	ServiceUserMXID     string   `yaml:"service_user_mxid"`
	AutoInviteMXIDs     []string `yaml:"auto_invite_mxids"`
}

type umConfig Config

func (c *Config) PostProcess() error { return nil }

func (tc *TeamsConnector) GetConfig() (string, any, up.Upgrader) {
	// Provide an example to print in --generate-config and allow Bridge v2 to load config.yaml at runtime
	return ExampleConfig, &tc.Config, nil
}
