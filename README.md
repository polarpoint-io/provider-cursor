# provider-cursor

> [!IMPORTANT]
> **Unofficial provider.** This is a community project. It is not made, approved, endorsed or
> supported by Anysphere, Inc. "Cursor" is a trademark of its owner and is used here only to
> describe what the provider manages. Contact Cursor support only about Cursor itself, not about
> this provider.

> [!WARNING]
> **Alpha.** Every kind is `v1alpha1` and has only been run against a mock of the Cursor API, not
> against a live account. Try it on a test team before relying on it.

A [Crossplane](https://crossplane.io/) provider for [Cursor](https://cursor.com), the AI code editor,
generated with [Upjet](https://github.com/crossplane/upjet) from the official
[cursor/cursor](https://github.com/cursor/terraform-provider-cursor) Terraform provider.

It covers all 9 resources in terraform-provider-cursor v0.9.1: Cursor Automations, and the rulesets,
grants, SSH certificate authorities and inbound IP allowlists of Cursor Origin. Each is published as a
cluster-scoped CRD under `*.cursor.crossplane.io` and a namespaced CRD under
`*.cursor.m.crossplane.io`, 18 managed resource CRDs in total. The Terraform provider does not manage
team members, spend limits or editor settings, so neither does this one. Its 6 data sources have no
Crossplane equivalent.

## Install

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-cursor
spec:
  package: xpkg.crossplane.io/polarpoint-io/provider-cursor:v0.1.0
```

## Credentials

The provider reads its configuration from a JSON secret whose keys are the argument names of the
Terraform provider.

| Key | Required | Meaning |
| --- | --- | --- |
| `token` | yes | Auth token for the Cursor API, used for Automations and Origin. |
| `endpoint` | no | Cursor API base URL, `https://api2.cursor.sh` by default. |
| `team_api_key` | no | Team Admin API key. Needed only for grants that set `userEmail`. |
| `organization_api_key` | no | Organization Admin API key. Needed only for grants that set `groupName`. |

```console
kubectl create secret generic cursor-creds -n crossplane-system \
  --from-literal=credentials='{"token":"'"$CURSOR_TOKEN"'"}'
```

```yaml
apiVersion: cursor.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: cursor-creds
      namespace: crossplane-system
      key: credentials
```

Namespaced managed resources use a `ClusterProviderConfig` or a namespaced `ProviderConfig` in the
`cursor.m.crossplane.io` group. Cluster-scoped ones use a `ProviderConfig` in `cursor.crossplane.io`.

## Usage

```yaml
apiVersion: platform.cursor.m.crossplane.io/v1alpha1
kind: Workflow
metadata:
  name: pr-review
  namespace: crossplane-system
spec:
  forProvider:
    name: PR review
    scope: team
    enabled: true
    prompt: Review the pull request. Focus on correctness and missing tests.
    trigger:
      - gitPullRequest:
          repos:
            - example-org/example-repo
          prAction: opened
          ignoreDraftPrs: true
    action:
      - prComment:
          allowInlineComments: true
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
```

[examples/](examples/) has manifests for every kind in both scopes. Use full resource names such as
`workflows.platform.cursor.m.crossplane.io` with kubectl, since both scopes share the short names.

## Kinds

| Group | Kind | Terraform resource |
| --- | --- | --- |
| `platform` | Workflow | `cursor_platform_workflow` |
| `origin` | RepoRuleset | `cursor_origin_repo_ruleset` |
| `origin` | RepoGrant | `cursor_origin_repo_grant` |
| `origin` | OwnerGrant | `cursor_origin_owner_grant` |
| `origin` | SSHCertificateAuthority | `cursor_origin_ssh_certificate_authority` |
| `origin` | SSHCertificateRequirement | `cursor_origin_ssh_certificate_requirement` |
| `origin` | InboundIPAllowlist | `cursor_origin_inbound_ip_allowlist` |
| `origin` | InboundIPAllowlistEntry | `cursor_origin_inbound_ip_allowlist_entry` |
| `origin` | InboundIPAllowlistEntrySet | `cursor_origin_inbound_ip_allowlist_entries` |

`InboundIPAllowlistEntrySet` owns every entry on its Origin namespace. Do not combine it with
`InboundIPAllowlistEntry` on the same namespace, or the two will undo each other's changes.

## References

| Kind | Field | Refers to |
| --- | --- | --- |
| SSHCertificateRequirement | `namespace` | SSHCertificateAuthority |
| InboundIPAllowlist | `namespace` | InboundIPAllowlistEntry |

Set `namespaceRef` rather than `namespace` where you can. It resolves only once the referenced object
exists in Cursor, so certificates are not required before there is an authority, and the allowlist is
not enforced before it has an entry. That does not check that the entry covers the address this
provider calls Cursor from, so make sure one does. References do not order deletion: when you remove an
allowlist, delete the `InboundIPAllowlist` first and its entries afterwards.

## External names and import

The external name is the Terraform `id`. To adopt an existing object, set
`crossplane.io/external-name` to it.

| Kind | External name |
| --- | --- |
| Workflow | Automation UUID |
| RepoRuleset | `rs_...` |
| SSHCertificateAuthority | `nsca_...` |
| InboundIPAllowlistEntry | `nsip_...` |
| RepoGrant | `<owner>/<repo>:<kind>:<principal>` |
| OwnerGrant | `<owner>:<kind>:<principal>` |
| SSHCertificateRequirement, InboundIPAllowlist, InboundIPAllowlistEntrySet | Origin namespace |

## Behaviour to know about

- **Deletion protection.** The kinds with a `deletionProtection` field are protected unless it is
  `false`. Deleting a protected resource is refused and reported on the resource. Set
  `deletionProtection: false`, before or after the delete, and it goes through. The Terraform provider
  would read the flag from state, which Crossplane no longer updates once a resource is being deleted,
  so this provider passes it the flag from `spec`
  ([deletion_protection.go](internal/clients/deletion_protection.go)).
- **Immutable fields.** Where Terraform would replace an object, for example when a grant moves to
  another repository, the provider refuses the change. Delete the resource and create a new one.
- **Rulesets that go missing.** Origin answers 404 both for a deleted ruleset and for one the token
  cannot see. The provider treats both as deleted and tries to create the ruleset again, so a token
  that loses access can show up as failed creates.

## Development

The Terraform provider runs inside this provider's process through Upjet's Terraform Plugin Framework
support. The image has no Terraform CLI. That is deliberate: through the CLI, most of these resources
fail their first read, before they exist, and are never created. It also means that `${...}` in a
prompt reaches Cursor as written instead of being evaluated as a Terraform expression.

Upstream keeps its provider in a Go `internal` package, so `third_party/terraform-provider-cursor`
holds a copy made by [hack/sync-terraform-provider.sh](hack/sync-terraform-provider.sh).

To move to a new release, change `TERRAFORM_PROVIDER_VERSION` in the Makefile and run:

```console
make submodules
make generate
go mod tidy
```

`make generate` fetches the provider schema and docs, refreshes the vendored copy, then runs the Upjet
pipeline, controller-gen and angryjet. New resources need an entry in
[config/external_name.go](config/external_name.go) and [config/overrides.go](config/overrides.go);
the tests in `config/` fail until they have one.

```console
make run           # run against the current kubeconfig
make build         # build the binary, image and package
make local-deploy  # install into a kind cluster
```

End-to-end tests with uptest need a real Cursor team. Put the credentials JSON in
`UPTEST_CLOUD_CREDENTIALS`, list the examples to run in `UPTEST_EXAMPLE_LIST`, then run `make e2e`.

## Report a bug

Open an [issue](https://github.com/polarpoint-io/provider-cursor/issues).
