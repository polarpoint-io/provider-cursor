/*
Copyright 2026 The polarpoint.io authors.
*/

// Package origin configures the Cursor Origin resources. The same
// configuration serves the cluster-scoped and the namespaced APIs.
package origin

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

const (
	argNamespace = "namespace"
	argOwner     = "owner"

	// extractObservedNamespace reads the namespace from status rather than
	// spec, so a reference only resolves once the referenced object exists.
	extractObservedNamespace = `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("namespace",true)`
)

// Configure applies the origin resource configurations.
func Configure(p *ujconfig.Provider) {
	for _, name := range []string{"cursor_origin_repo_grant", "cursor_origin_owner_grant"} {
		p.AddResourceConfigurator(name, func(r *ujconfig.Resource) {
			// A grant names its principal with exactly one of these. The
			// provider stores the ID it resolved from user_email or group_name
			// in user or group, and copying that into spec would set two.
			r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields,
				"user_email", "group_name", "user", "group", "team_group")
		})
	}

	for _, name := range []string{"cursor_origin_ssh_certificate_authority", "cursor_origin_ssh_certificate_requirement"} {
		p.AddResourceConfigurator(name, func(r *ujconfig.Resource) {
			// owner is a deprecated alias of namespace. Offer only namespace
			// in spec, which then becomes required.
			ujconfig.MoveToStatus(r.TerraformResource, argOwner)
			ns := r.TerraformResource.Schema[argNamespace]
			ns.Required, ns.Optional, ns.Computed = true, false, false
		})
	}

	// Requiring certificates needs an authority on the namespace first.
	p.AddResourceConfigurator("cursor_origin_ssh_certificate_requirement", func(r *ujconfig.Resource) {
		r.References[argNamespace] = ujconfig.Reference{
			TerraformName: "cursor_origin_ssh_certificate_authority",
			Extractor:     extractObservedNamespace,
		}
	})

	// Enforcing an allowlist before it admits the caller locks the caller out.
	p.AddResourceConfigurator("cursor_origin_inbound_ip_allowlist", func(r *ujconfig.Resource) {
		r.References[argNamespace] = ujconfig.Reference{
			TerraformName: "cursor_origin_inbound_ip_allowlist_entry",
			Extractor:     extractObservedNamespace,
		}
	})
}
