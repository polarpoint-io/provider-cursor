// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	inboundipallowlist "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/inboundipallowlist"
	inboundipallowlistentry "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/inboundipallowlistentry"
	inboundipallowlistentryset "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/inboundipallowlistentryset"
	ownergrant "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/ownergrant"
	repogrant "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/repogrant"
	reporuleset "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/reporuleset"
	sshcertificateauthority "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/sshcertificateauthority"
	sshcertificaterequirement "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/origin/sshcertificaterequirement"
	workflow "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/platform/workflow"
	providerconfig "github.com/polarpoint-io/provider-cursor/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		inboundipallowlist.Setup,
		inboundipallowlistentry.Setup,
		inboundipallowlistentryset.Setup,
		ownergrant.Setup,
		repogrant.Setup,
		reporuleset.Setup,
		sshcertificateauthority.Setup,
		sshcertificaterequirement.Setup,
		workflow.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		inboundipallowlist.SetupGated,
		inboundipallowlistentry.SetupGated,
		inboundipallowlistentryset.SetupGated,
		ownergrant.SetupGated,
		repogrant.SetupGated,
		reporuleset.SetupGated,
		sshcertificateauthority.SetupGated,
		sshcertificaterequirement.SetupGated,
		workflow.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		inboundipallowlist.SetupWebhookWithManager,
		inboundipallowlistentry.SetupWebhookWithManager,
		inboundipallowlistentryset.SetupWebhookWithManager,
		ownergrant.SetupWebhookWithManager,
		repogrant.SetupWebhookWithManager,
		reporuleset.SetupWebhookWithManager,
		sshcertificateauthority.SetupWebhookWithManager,
		sshcertificaterequirement.SetupWebhookWithManager,
		workflow.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
