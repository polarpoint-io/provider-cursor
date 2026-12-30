/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// unresolvedPrincipal is what reading a grant reports until the first create has
// resolved its user_email or group_name to an ID.
var unresolvedPrincipal = []string{"has not been resolved to a user ID", "has not been resolved to a group ID"}

// ExternalNameConfigs contains all external name configurations for this
// provider. Every Cursor object is identified by a computed "id": either one
// the API assigns (automations, rulesets, authorities, allowlist entries) or
// one the Terraform provider derives from the arguments (grants, and the
// settings that exist once per Origin namespace).
var ExternalNameConfigs = map[string]config.ExternalName{
	// platform
	// Automation UUID: 2a8efc75-f628-4306-aa8f-36d7e9ae9f3d
	"cursor_platform_workflow": identifierFromProvider("automation ID is empty", "automation ID is not set"),

	// origin
	// Ruleset ID: rs_01k2ja2000e0080000000000t7
	"cursor_origin_repo_ruleset": identifierFromProvider("ruleset id is required", "Origin API returned HTTP 404"),
	// owner/repo:kind:principal, e.g. acme/rocket:user:user_01...
	"cursor_origin_repo_grant": identifierFromProvider(unresolvedPrincipal...),
	// owner:kind:principal, e.g. acme:team_group:members
	"cursor_origin_owner_grant": identifierFromProvider(unresolvedPrincipal...),
	// Authority ID: nsca_01k2ja2000e0080000000000s5
	"cursor_origin_ssh_certificate_authority": config.IdentifierFromProvider,
	// The namespace slug; one per namespace.
	"cursor_origin_ssh_certificate_requirement": config.IdentifierFromProvider,
	// The namespace slug; one per namespace.
	"cursor_origin_inbound_ip_allowlist": config.IdentifierFromProvider,
	// Entry ID: nsip_01k2ja2000e0080000000000c4
	"cursor_origin_inbound_ip_allowlist_entry": identifierFromProvider("entry id is required"),
	// The namespace slug; one per namespace.
	"cursor_origin_inbound_ip_allowlist_entries": config.IdentifierFromProvider,
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, 0, len(ExternalNameConfigs))
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l = append(l, name+"$")
	}
	return l
}
