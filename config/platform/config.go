/*
Copyright 2026 The polarpoint.io authors.
*/

// Package platform configures the Cursor Automations resources. The same
// configuration serves the cluster-scoped and the namespaced APIs.
package platform

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// Configure applies the platform resource configurations.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("cursor_platform_workflow", func(r *ujconfig.Resource) {
		// The server derives model from model_selection and reports both, but
		// the Terraform provider rejects a configuration that sets both.
		// Copying the observed values into spec would break the resource.
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "model", "model_selection")
	})
}
