package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

type configurationChecks struct {
	pluginv1.UnimplementedConfigurationChecksServer
}

func connectionURL(entries []*pluginv1.ConfigEntry) (string, error) {
	for _, entry := range entries {
		if entry.GetKey() != "connection" {
			continue
		}
		var cfg struct {
			URL string `json:"url"`
		}
		encoded, err := json.Marshal(entry.GetValue().AsMap())
		if err != nil || json.Unmarshal(encoded, &cfg) != nil {
			return "", fmt.Errorf("Invalid RomM connection settings")
		}
		return strings.TrimRight(strings.TrimSpace(cfg.URL), "/"), nil
	}
	return "", nil
}

// TestConfiguration probes only staged configuration and persists nothing.
// The unauthenticated heartbeat verifies the server, not a profile's sign-in.
func (*configurationChecks) TestConfiguration(ctx context.Context, req *pluginv1.TestConfigurationRequest) (*pluginv1.TestConfigurationResponse, error) {
	base, err := connectionURL(req.GetConfig())
	if err != nil {
		return &pluginv1.TestConfigurationResponse{Message: err.Error()}, nil
	}
	target, err := url.Parse(base)
	if err != nil || target.Host == "" || target.User != nil || (target.Scheme != "http" && target.Scheme != "https") || target.RawQuery != "" || target.Fragment != "" {
		return &pluginv1.TestConfigurationResponse{Message: "Enter a RomM HTTP or HTTPS base address without credentials, query or fragment."}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/heartbeat", nil)
	if err != nil {
		return &pluginv1.TestConfigurationResponse{Message: "Invalid RomM base address."}, nil
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return &pluginv1.TestConfigurationResponse{Message: "Could not reach RomM. Check the base address and the server connection."}, nil
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return &pluginv1.TestConfigurationResponse{Message: fmt.Sprintf("RomM heartbeat returned HTTP %d. Check the base address and reverse proxy access.", response.StatusCode)}, nil
	}
	var heartbeat struct {
		System struct {
			Version string `json:"VERSION"`
		} `json:"SYSTEM"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 512<<10)).Decode(&heartbeat) != nil || strings.TrimSpace(heartbeat.System.Version) == "" {
		return &pluginv1.TestConfigurationResponse{Message: "The address did not return a RomM heartbeat. Use the RomM server base address."}, nil
	}
	return &pluginv1.TestConfigurationResponse{Ok: true}, nil
}
