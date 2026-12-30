/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	"encoding/json"
	"slices"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// TestEveryTerraformResourceIsConfigured fails when a new version of the
// Terraform provider adds a resource that the tables here do not know.
func TestEveryTerraformResourceIsConfigured(t *testing.T) {
	var doc struct {
		ProviderSchemas map[string]struct {
			ResourceSchemas map[string]json.RawMessage `json:"resource_schemas"`
		} `json:"provider_schemas"`
	}
	if err := json.Unmarshal([]byte(providerSchema), &doc); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, p := range doc.ProviderSchemas {
		for name := range p.ResourceSchemas {
			seen++
			if _, ok := ExternalNameConfigs[name]; !ok {
				t.Errorf("%s has no external name configuration", name)
			}
			if _, ok := groupKindOverrides[name]; !ok {
				t.Errorf("%s has no group and kind", name)
			}
		}
	}
	if seen != len(ExternalNameConfigs) || seen != len(groupKindOverrides) {
		t.Errorf("schema has %d resources, external names %d, kinds %d", seen, len(ExternalNameConfigs), len(groupKindOverrides))
	}
}

func TestMutuallyExclusiveFieldsAreNotLateInitialized(t *testing.T) {
	want := map[string][]string{
		"cursor_platform_workflow":  {"model", "model_selection"},
		"cursor_origin_repo_grant":  {"user_email", "group_name", "user", "group", "team_group"},
		"cursor_origin_owner_grant": {"user_email", "group_name", "user", "group", "team_group"},
	}
	for scope, p := range map[string]*ujconfig.Provider{"cluster": GetProvider(), "namespaced": GetProviderNamespaced()} {
		for name, fields := range want {
			for _, f := range fields {
				if !slices.Contains(p.Resources[name].LateInitializer.IgnoredFields, f) {
					t.Errorf("%s %s: %s would be late-initialized", scope, name, f)
				}
			}
		}
	}
}
