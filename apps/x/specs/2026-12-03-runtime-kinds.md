# x.grafana.app: runtime-defined kinds

Status: first PR implemented, 2026-12-03 (draft #139564). The router follow-ups below aren't built yet.
Packages: `apps/x`, `pkg/registry/apps/x`, `pkg/tests/apis/x`

## Context

We want users to define their own first-class, app-sdk-style kinds at runtime, much like CRDs in
Kubernetes. Two earlier pieces of work set this up:

- **Serving (#139464, router POC).** An _owner_ exposes manifests, and the router serves each one as
  a real API group, `<name>.<namespace>.<owner group>`. A group is visible only to callers in its
  namespace, is stored as ordinary unified-storage rows, and has its own roles. The POC's owner is a
  demo plugin, `demo-manifest-app`, which publishes its manifests through a polled, cluster-scoped
  `_manifests` route.
- **Stored definitions (separate design).** Two kinds hold a group's definition: an `ApiGroup` (one
  per manifest) and a `KindDefinition` (kind, plural, schema, versions). The owner joins the two into
  manifests.

This app is that owner, built as a core app instead of a plugin.

## Naming

- App group: `x.grafana.app`. Its app-sdk `appName` is `xapp`, because the app-sdk requires at
  least two characters. `groupOverride` sets the group.
- Runtime groups: `<name>.<namespace>.x.grafana.app`, for example
  `inventory.stacks-123.x.grafana.app`.
- The `*.x.grafana.app` suffix belongs to this app alone. So a runtime group can never collide with a
  plugin group (`*.ext.grafana.app`) or a core app, and the parse is unambiguous: exactly
  `<name>.<namespace>` comes before `.x.grafana.app`.

### Alternatives considered

- **`custom.ext.grafana.app` or `kinds.ext.grafana.app`.** These work with #139464 unchanged, which
  requires owners to be `<label>.ext.grafana.app`. But runtime groups would share the plugin
  namespace.
- **A bare `ext.grafana.app` owner, with groups `<name>.<namespace>.ext.grafana.app`.** The POC
  rejects it:
  - `parseNamespacedGroups` only accepts `*.ext.grafana.app` owners.
  - `namespacedgroups.Owner` would read the namespace label as the owner.
  - Runtime groups would mix with plugin groups. Telling them apart would need a label-count rule,
    plus an exception for the existing two-label group `assistant.alertrules.ext.grafana.app`.

## API (`v0alpha1`)

The version is `served: false`. To turn it on:

```ini
[grafana-apiserver]
runtime_config = x.grafana.app/v0alpha1=true
```

### `ApiGroup` (namespaced)

- `metadata.name`: the group's name. A DNS label of at most 15 characters.
- `spec.title`: required, not blank. Becomes the manifest's `AppDisplayName`.
- `spec.description`: optional.

Roles and role bindings are deferred. Until then, the router's default reader and writer roles
cover every kind.

### `KindDefinition` (namespaced)

- `metadata.name`: must be `<plural>.<group>`, as with a CRD, so each plural is unique within its group.
- `spec.group`: the name of an `ApiGroup` in the same namespace.
- `spec.kind`: must match `^[A-Z][a-zA-Z0-9]*$`, at most 31 characters.
- `spec.plural`: the lowercase resource name in the API path. A DNS label of at most 31 characters.
- `spec.folderScoped`: optional, defaults to false. (The app-sdk's own default for a nil
  `FolderScoped` is true, so the builder always sets it.)
- `spec.versions`: `[{ name, schema, selectableFields? }]`.
  - The list leaves room for more versions later. For now it must hold exactly one, named
    `v0alpha1`, because conversion is out of scope.
  - `schema` is the OpenAPI v3 schema of the kind's `spec`.

There is no `spec.scope`: declared kinds are always namespaced.

### No custom routes

The POC's plugin owner needed a `_manifests` HTTP route, because the router can reach a plugin only
through `CallRoute`. This app is a core app, so the router can import its Go package and watch the
two kinds directly. That also removes the POC's paging-cursor problem and its poll delay.

## Manifest builder (`apps/x/pkg/manifests`)

`Build(groups []ApiGroup, kinds []KindDefinition) ([]*app.ManifestData, []error)` is a pure
function with no I/O, so the router can feed it from an informer.

- Groups and kinds are joined by `(namespace, spec.group)`.
- Each group becomes one `ManifestData`:
  - `Group`: `<name>.<namespace>.x.grafana.app`
  - `AppName`: the group's name
  - `AppDisplayName`: `spec.title`, or the name when the title is empty
  - one served version, `v0alpha1`, which is also the `PreferredVersion`
- `KindManifest(def)` maps a definition to an `app.ManifestVersionKind`:
  - `Scope` is `Namespaced`, and `Resource` and `Plural` are `spec.plural`.
  - The object schema is `{type: object, properties: {spec: <schema>}, required: [spec]}`, built with
    `app.VersionSchemaFromMap`.
  - The schema is deep-copied, because informer objects are shared.
- Groups with no kinds are left out.
- Some definitions are left out and returned as errors for the caller to log:
  - one whose group is missing
  - one whose kind another definition of its group already declares. Definitions are taken in
    (namespace, name) order, so which one wins doesn't depend on input order.
  - one that fails `KindManifest`
- Groups are sorted by name, and each group's kinds by kind name, so the router's per-manifest keys
  stay stable.

## Admission (`apps/x/pkg/app/validate.go`)

### `ApiGroup`

- **Create and update:**
  - The name is a DNS label of at most 15 characters.
  - The full group is a valid DNS-1123 subdomain.
  - `spec.title` isn't blank.
- **Delete:** refused while any `KindDefinition` in the namespace names the group, so stored kinds
  never lose their group. Delete validation reads the object from `OldObject`, because the
  installer leaves `Object` nil on delete.

### `KindDefinition`

- **Create and update:**
  - The formats and length limits above.
  - The name is `<plural>.<group>`.
  - The named `ApiGroup` exists.
  - No other definition in the group declares the same kind.
  - Exactly one version, `v0alpha1`.
  - The schema compiles: `AsCRDOpenAPI3` succeeds, which also catches unresolvable `$ref`s.
  - The kind passes `ManifestData.Validate()` in a manifest of its own, which is how the router will
    see it.
- **Update:** `spec.group`, `spec.kind` and `spec.plural` can't change, because the router serves
  stored objects by group and plural. Schema changes are allowed. Compatibility checks come later.

### Length limits and RBAC actions

The limits keep each declared kind's RBAC actions, `<group>/<plural>:<verb>`, within the
190-character `action` column. The longest is 132 characters: a 15-character name and a 63-character
namespace give a 93-character group, plus a 31-character plural and `:delete`. So no separate
action-length check is needed.

## Access (`apps/x/pkg/app/authorizer.go`)

- Users with the Viewer role or above can get, list and watch.
- Every other verb requires Admin, because a definition adds an API group to the whole namespace.
- Grafana's own service identity is allowed, via `identity.IsServiceIdentityAuth`. Other access
  policies aren't.

The plan was to grant these through manifest roles. No manifest-role authorizer exists for core
apps, so this follows shorturl's authorizer instead.

## Registration

- `pkg/registry/apps/x/register.go` builds the installer with `simple.NewAppProvider` and
  `appsdkapiserver.NewDefaultAppInstaller`, as `pkg/registry/apps/quotas` does.
- `ProvideAppInstallers` always adds it. The unserved version keeps the app off without a feature
  flag.
- Other files touched:
  - `go.work` and the root `go.mod`, which needs both a `replace` and a `require`
  - `pkg/server/bootstrap/wire/wire_gen.go` (`make gen-go`)
  - CODEOWNERS: `@grafana/grafana-app-platform-squad`

## Tests

- **`apps/x/pkg/manifests`:**
  - joining across namespaces and groups
  - a missing group, and an empty group
  - duplicate kinds, with the same winner in either input order
  - sorting, folder scoping, and the copied schema
  - the version rules
- **`apps/x/pkg/app`:** table-driven admission tests, one case per rule, using fake stores.
- **`pkg/tests/apis/x` (`TestIntegrationXApp`):** runs against a real API server with unified
  storage, with the app turned on.
  - An Editor can't write. A Viewer can list.
  - The admission rejections work: a missing group, a duplicate kind, a wrong name, and deleting a
    group that is in use.
  - The listed objects build the expected manifest, and it validates.
  - Deleting in order works.

## Follow-ups (on #139464)

1. **Router owner config:** accept `x.grafana.app` as a namespaced-groups owner. Today
   `parseNamespacedGroups` allows only `*.ext.grafana.app`, through `isPluginManifestGroup`.
   `parseNamespacedGroup` already handles owner `x.grafana.app`.
2. **Router source:** add one next to `plugin_manifests_namespaced.go` that watches `ApiGroup` and
   `KindDefinition` through an informer and calls `manifests.Build`. It replaces the polled
   `_manifests` route.
3. **Storage RBAC:** `pkg/storage/unified/resource/access.go` always enforces RBAC for
   `*.ext.grafana.app` and app-plugin groups. Extend it to `*.x.grafana.app`.
4. **Identity:**
   - Generalize `namespacedgroups.Owner`, which is hardcoded to the plugin group suffix, so that
     `<name>.<namespace>.x.grafana.app` maps to the owner `x.grafana.app`.
   - Make sure `AccessClaimsHook` and the Grafana service identity carry permissions for the
     `x.grafana.app` family. authlib's wildcard list (`*.ext.grafana.app`, …) doesn't cover them.
5. **Open questions:**
   - roles in Cloud (GlobalRoles are cluster-wide)
   - telling users when the router rejects a manifest (status conditions?)
   - multiple versions and conversion
   - group roles and role bindings on `ApiGroup`

## Known limitations

- `apps/x` builds only in workspace mode. With `GOWORK=off`, the pinned `pkg/apimachinery` doesn't
  compile; shorturl fails the same way.
- Admission's lookups run as the caller and aren't transactional. Two concurrent creates could both
  pass the duplicate-kind check. `Build` resolves such a conflict deterministically.
