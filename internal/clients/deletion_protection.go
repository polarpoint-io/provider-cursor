/*
Copyright 2026 The polarpoint.io authors.
*/

package clients

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/pkg/errors"

	ujresource "github.com/crossplane/upjet/v2/pkg/resource"
)

const argDeletionProtection = "deletion_protection"

// The Origin resources refuse to be deleted while deletion_protection is true,
// which is the default. The Terraform provider reads that flag from the state,
// where an apply has stored it. Crossplane never updates a managed resource
// that is being deleted, so once somebody has deleted a protected one, setting
// spec.forProvider.deletionProtection to false would not reach the state and
// the managed resource could never go away.
//
// protectedProvider closes that gap: it hands the flag from the spec to Delete.
type protectedProvider struct {
	fwprovider.Provider
	protected bool
}

// withDeletionProtection wraps p so that deletes honour the current value of
// deletion_protection in the spec of tr. An unset flag means protected.
func withDeletionProtection(p fwprovider.Provider, tr ujresource.Terraformed) (fwprovider.Provider, error) {
	params, err := tr.GetMergedParameters(true)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get parameters")
	}
	protected, ok := params[argDeletionProtection].(bool)
	return &protectedProvider{Provider: p, protected: protected || !ok}, nil
}

// Resources implements provider.Provider.
func (p *protectedProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	upstream := p.Provider.Resources(ctx)
	out := make([]func() fwresource.Resource, len(upstream))
	for i, newResource := range upstream {
		out[i] = func() fwresource.Resource {
			r := newResource()
			schema := &fwresource.SchemaResponse{}
			r.Schema(ctx, fwresource.SchemaRequest{}, schema)
			if _, ok := schema.Schema.Attributes[argDeletionProtection]; !ok {
				return r
			}
			// Every protected resource implements these. The assertion is
			// covered by a test, so a new upstream release cannot break it
			// unnoticed.
			full, ok := r.(protectableResource)
			if !ok {
				return r
			}
			w := &protectedResource{protectableResource: full, protected: p.protected}
			if u, ok := r.(fwresource.ResourceWithUpgradeState); ok {
				return &upgradableProtectedResource{protectedResource: w, upgrader: u}
			}
			return w
		}
	}
	return out
}

// protectableResource lists the optional interfaces the framework looks for
// that the protected resources implement. Embedding it keeps them visible.
type protectableResource interface {
	fwresource.ResourceWithConfigure
	fwresource.ResourceWithImportState
	fwresource.ResourceWithModifyPlan
	fwresource.ResourceWithValidateConfig
}

type protectedResource struct {
	protectableResource
	protected bool
}

// Delete implements resource.Resource.
func (r *protectedResource) Delete(ctx context.Context, req fwresource.DeleteRequest, resp *fwresource.DeleteResponse) {
	resp.Diagnostics.Append(req.State.SetAttribute(ctx, path.Root(argDeletionProtection), r.protected)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.protectableResource.Delete(ctx, req, resp)
}

// upgradableProtectedResource is a protectedResource that also upgrades state.
type upgradableProtectedResource struct {
	*protectedResource
	upgrader fwresource.ResourceWithUpgradeState
}

// UpgradeState implements resource.ResourceWithUpgradeState.
func (r *upgradableProtectedResource) UpgradeState(ctx context.Context) map[int64]fwresource.StateUpgrader {
	return r.upgrader.UpgradeState(ctx)
}
