package main

import (
	"context"
	_ "embed"
	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	publicmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
	sdkruntime "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	pluginimpl "github.com/attmonk/attmonk-plugin-romm/internal/plugin"
	"github.com/attmonk/attmonk-plugin-romm/internal/romm"
	"os"
)

//go:embed manifest.json
var manifestJSON []byte
var buildVersion string

func main() {
	manifest, err := publicmanifest.LoadWithChecksum(manifestJSON, buildVersion)
	if err != nil {
		panic(err)
	}
	if err = publicmanifest.ValidateCatalogPresentation(manifest, "https://github.com/attmonk/attmonk-plugin-romm"); err != nil {
		panic(err)
	}
	if len(os.Args) > 1 && os.Args[1] == "manifest" {
		sdkruntime.ServeManifestWithOptions(manifestJSON, buildVersion, sdkruntime.CapabilityServers{}, sdkruntime.WithConfigurationChecks(&configurationChecks{}))
		return
	}
	dir := os.Getenv("ROMM_DATA_DIR")
	if dir == "" {
		dir = "/var/lib/continuum/plugins/silo.attmonk.romm"
	}
	engine, err := romm.New(dir)
	if err != nil {
		panic(err)
	}
	server := &pluginimpl.Server{Engine: engine}
	defer server.Close()
	sdkruntime.ServeManifestWithOptions(manifestJSON, buildVersion, sdkruntime.CapabilityServers{HttpRoutes: server},
		sdkruntime.WithConfigurationChecks(&configurationChecks{}),
		sdkruntime.WithConfigure(func(_ context.Context, entries []*pluginv1.ConfigEntry) error {
			base, err := connectionURL(entries)
			if err != nil {
				return err
			}
			// Invalid saved settings must not prevent a fresh process from
			// serving setup and staged configuration checks.
			_ = engine.Configure(base)
			return nil
		}))
}
