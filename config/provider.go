package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/cursor/terraform-provider-cursor/xpprovider"

	"github.com/polarpoint-io/provider-cursor/config/origin"
	"github.com/polarpoint-io/provider-cursor/config/platform"
)

const (
	resourcePrefix = "cursor"
	modulePath     = "github.com/polarpoint-io/provider-cursor"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns provider configuration
func GetProvider() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("cursor.crossplane.io"),
		ujconfig.WithIncludeList([]string{}),
		ujconfig.WithTerraformPluginFrameworkProvider(xpprovider.New()),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
			GroupKindOverrides(),
			DropGeneratedExamples(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		origin.Configure,
		platform.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}

// GetProviderNamespaced returns the namespaced provider configuration
func GetProviderNamespaced() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("cursor.m.crossplane.io"),
		ujconfig.WithIncludeList([]string{}),
		ujconfig.WithTerraformPluginFrameworkProvider(xpprovider.New()),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
			GroupKindOverrides(),
			DropGeneratedExamples(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		origin.Configure,
		platform.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
