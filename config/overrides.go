/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// The short API groups this provider publishes, under cursor.crossplane.io.
const (
	groupPlatform = "platform"
	groupOrigin   = "origin"
)

// groupKindOverrides maps a Terraform resource name onto the short API group
// and kind its CRD should use.
//
// The set of allowlist entries is InboundIPAllowlistEntrySet rather than the
// derived InboundIPAllowlistEntries, because the plural of the latter is the
// same as the plural of InboundIPAllowlistEntry and the CRDs would collide.
var groupKindOverrides = map[string]struct {
	group string
	kind  string
}{
	// platform.cursor.crossplane.io
	"cursor_platform_workflow": {group: groupPlatform, kind: "Workflow"},

	// origin.cursor.crossplane.io
	"cursor_origin_repo_ruleset":                 {group: groupOrigin, kind: "RepoRuleset"},
	"cursor_origin_repo_grant":                   {group: groupOrigin, kind: "RepoGrant"},
	"cursor_origin_owner_grant":                  {group: groupOrigin, kind: "OwnerGrant"},
	"cursor_origin_ssh_certificate_authority":    {group: groupOrigin, kind: "SSHCertificateAuthority"},
	"cursor_origin_ssh_certificate_requirement":  {group: groupOrigin, kind: "SSHCertificateRequirement"},
	"cursor_origin_inbound_ip_allowlist":         {group: groupOrigin, kind: "InboundIPAllowlist"},
	"cursor_origin_inbound_ip_allowlist_entry":   {group: groupOrigin, kind: "InboundIPAllowlistEntry"},
	"cursor_origin_inbound_ip_allowlist_entries": {group: groupOrigin, kind: "InboundIPAllowlistEntrySet"},
}

// GroupKindOverrides returns a ResourceOption that applies the group and kind
// overrides in groupKindOverrides.
func GroupKindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if o, ok := groupKindOverrides[r.Name]; ok {
			r.ShortGroup = o.group
			r.Kind = o.kind
		}
	}
}

// DropGeneratedExamples returns a ResourceOption that stops Upjet deriving
// example manifests from the Terraform docs. It renders single nested blocks as
// lists, which the CRDs reject, and mixes up reference labels. The manifests in
// examples/ cover every kind instead.
func DropGeneratedExamples() config.ResourceOption {
	return func(r *config.Resource) {
		if r.MetaResource != nil {
			r.MetaResource.Examples = nil
		}
	}
}
