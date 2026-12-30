/*
Copyright 2026 The polarpoint.io authors.
*/

package clients

import (
	"context"
	"testing"

	"github.com/cursor/terraform-provider-cursor/xpprovider"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/polarpoint-io/provider-cursor/apis/namespaced/origin/v1alpha1"
)

// optionalInterfaces reports which of the framework's optional resource
// interfaces r implements.
func optionalInterfaces(r fwresource.Resource) map[string]bool {
	out := map[string]bool{}
	_, out["Configure"] = r.(fwresource.ResourceWithConfigure)
	_, out["ConfigValidators"] = r.(fwresource.ResourceWithConfigValidators)
	_, out["ImportState"] = r.(fwresource.ResourceWithImportState)
	_, out["ModifyPlan"] = r.(fwresource.ResourceWithModifyPlan)
	_, out["MoveState"] = r.(fwresource.ResourceWithMoveState)
	_, out["UpgradeState"] = r.(fwresource.ResourceWithUpgradeState)
	_, out["ValidateConfig"] = r.(fwresource.ResourceWithValidateConfig)
	_, out["Identity"] = r.(fwresource.ResourceWithIdentity)
	_, out["UpgradeIdentity"] = r.(fwresource.ResourceWithUpgradeIdentity)
	return out
}

func TestProtectedProviderWrapsEveryProtectedResource(t *testing.T) {
	ctx := context.Background()
	upstream := xpprovider.New().Resources(ctx)
	wrapped := (&protectedProvider{Provider: xpprovider.New()}).Resources(ctx)
	if len(upstream) != len(wrapped) {
		t.Fatalf("got %d resources, want %d", len(wrapped), len(upstream))
	}
	count := 0
	for i := range upstream {
		raw, got := upstream[i](), wrapped[i]()
		meta, schema := &fwresource.MetadataResponse{}, &fwresource.SchemaResponse{}
		raw.Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "cursor"}, meta)
		raw.Schema(ctx, fwresource.SchemaRequest{}, schema)

		_, plain := got.(*protectedResource)
		_, upgradable := got.(*upgradableProtectedResource)
		_, hasFlag := schema.Schema.Attributes[argDeletionProtection]
		if hasFlag {
			count++
		}
		if hasFlag != (plain || upgradable) {
			t.Errorf("%s: has flag %v, but got a %T", meta.TypeName, hasFlag, got)
		}
		want, have := optionalInterfaces(raw), optionalInterfaces(got)
		for name := range want {
			if want[name] != have[name] {
				t.Errorf("%s: %s implemented = %v after wrapping, want %v", meta.TypeName, name, have[name], want[name])
			}
		}
	}
	if count == 0 {
		t.Error("no resource has deletion_protection")
	}
}

func TestWithDeletionProtection(t *testing.T) {
	yes, no := true, false
	for name, tc := range map[string]struct {
		forProvider, initProvider *bool
		want                      bool
	}{
		"UnsetIsProtected":     {want: true},
		"True":                 {forProvider: &yes, want: true},
		"False":                {forProvider: &no, want: false},
		"FromInitProvider":     {initProvider: &no, want: false},
		"ForProviderOverrides": {forProvider: &yes, initProvider: &no, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			mg := &v1alpha1.RepoRuleset{}
			mg.Spec.ForProvider.DeletionProtection = tc.forProvider
			mg.Spec.InitProvider.DeletionProtection = tc.initProvider
			p, err := withDeletionProtection(xpprovider.New(), mg)
			if err != nil {
				t.Fatal(err)
			}
			if got := p.(*protectedProvider).protected; got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
