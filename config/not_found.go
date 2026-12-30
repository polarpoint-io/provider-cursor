/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// identifierFromProvider is config.IdentifierFromProvider for resources whose
// Read reports an error, rather than an empty state, when the object does not
// exist or has not been created yet. Crossplane reads a resource before it
// creates it, so without this the resource would never be created.
//
// notFound lists fragments of the error details that mean "not found".
func identifierFromProvider(notFound ...string) config.ExternalName {
	e := config.IdentifierFromProvider
	e.IsNotFoundDiagnosticFn = func(diags []*tfprotov6.Diagnostic) bool {
		found := false
		for _, d := range diags {
			if d.Severity != tfprotov6.DiagnosticSeverityError {
				continue
			}
			if !containsAny(d.Detail, notFound) {
				return false
			}
			found = true
		}
		return found
	}
	return e
}

func containsAny(s string, fragments []string) bool {
	for _, f := range fragments {
		if strings.Contains(s, f) {
			return true
		}
	}
	return false
}
