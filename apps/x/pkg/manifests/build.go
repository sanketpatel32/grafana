// Package manifests turns stored ApiGroup and KindDefinition objects into the
// app manifests of the runtime API groups they declare.
package manifests

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/grafana/grafana-app-sdk/app"
	"github.com/grafana/grafana-app-sdk/resource"
	"k8s.io/apimachinery/pkg/runtime"

	xv0alpha1 "github.com/grafana/grafana/apps/x/pkg/apis/xapp/v0alpha1"
)

const (
	// GroupSuffix ends every runtime API group: <name>.<namespace>.x.grafana.app.
	GroupSuffix = "." + xv0alpha1.APIGroup

	// Version is the only version a runtime API group serves for now.
	Version = "v0alpha1"
)

// GroupName is the runtime API group an ApiGroup named name declares in namespace.
func GroupName(name, namespace string) string {
	return name + "." + namespace + GroupSuffix
}

// KindName is the name a KindDefinition must have: <plural>.<group>.
func KindName(plural, group string) string {
	return plural + "." + group
}

// Build joins groups and kinds into one manifest per ApiGroup that has at least one
// kind, sorted by group, with each group's kinds sorted by kind name.
//
// Objects that can't be served are left out, and each is reported in the returned
// errors: a KindDefinition naming a missing ApiGroup, one whose kind another
// KindDefinition of its group already declares, and one that fails KindManifest.
func Build(groups []xv0alpha1.ApiGroup, kinds []xv0alpha1.KindDefinition) ([]*app.ManifestData, []error) {
	type groupKey struct{ namespace, name string }

	var errs []error
	byGroup := make(map[groupKey]*app.ManifestData, len(groups))
	for i := range groups {
		g := &groups[i]
		byGroup[groupKey{g.Namespace, g.Name}] = &app.ManifestData{
			AppName:          g.Name,
			AppDisplayName:   cmp.Or(g.Spec.Title, g.Name),
			Group:            GroupName(g.Name, g.Namespace),
			PreferredVersion: Version,
			Versions:         []app.ManifestVersion{{Name: Version, Served: true}},
		}
	}

	// Sorted by namespace and name, so which of two duplicates wins doesn't depend
	// on the input order.
	sorted := make([]*xv0alpha1.KindDefinition, len(kinds))
	for i := range kinds {
		sorted[i] = &kinds[i]
	}
	slices.SortFunc(sorted, func(a, b *xv0alpha1.KindDefinition) int {
		return cmp.Or(cmp.Compare(a.Namespace, b.Namespace), cmp.Compare(a.Name, b.Name))
	})

	for _, def := range sorted {
		manifest, ok := byGroup[groupKey{def.Namespace, def.Spec.Group}]
		if !ok {
			errs = append(errs, fmt.Errorf("kind definition %s/%s: api group %q not found", def.Namespace, def.Name, def.Spec.Group))
			continue
		}
		version := &manifest.Versions[0]
		if slices.ContainsFunc(version.Kinds, func(k app.ManifestVersionKind) bool { return k.Kind == def.Spec.Kind }) {
			errs = append(errs, fmt.Errorf("kind definition %s/%s: kind %q is already declared in %s", def.Namespace, def.Name, def.Spec.Kind, manifest.Group))
			continue
		}
		kind, err := KindManifest(def)
		if err != nil {
			errs = append(errs, fmt.Errorf("kind definition %s/%s: %w", def.Namespace, def.Name, err))
			continue
		}
		version.Kinds = append(version.Kinds, kind)
	}

	manifests := make([]*app.ManifestData, 0, len(byGroup))
	for _, manifest := range byGroup {
		if len(manifest.Versions[0].Kinds) == 0 {
			continue
		}
		slices.SortFunc(manifest.Versions[0].Kinds, func(a, b app.ManifestVersionKind) int { return cmp.Compare(a.Kind, b.Kind) })
		manifests = append(manifests, manifest)
	}
	slices.SortFunc(manifests, func(a, b *app.ManifestData) int { return cmp.Compare(a.Group, b.Group) })
	return manifests, errs
}

// KindManifest is the manifest kind a KindDefinition declares, at Version. It is
// always namespaced, and its object schema has the definition's schema as its spec.
func KindManifest(def *xv0alpha1.KindDefinition) (app.ManifestVersionKind, error) {
	if len(def.Spec.Versions) != 1 || def.Spec.Versions[0].Name != Version {
		return app.ManifestVersionKind{}, fmt.Errorf("exactly one version, %s, is required", Version)
	}
	v := def.Spec.Versions[0]

	// The definition may be shared, such as an informer's cached object, and
	// VersionSchemaFromMap keeps the map it's given.
	spec := runtime.DeepCopyJSON(v.Schema)
	schema, err := app.VersionSchemaFromMap(map[string]any{
		def.Spec.Kind: map[string]any{
			"type":       "object",
			"properties": map[string]any{"spec": spec},
			"required":   []any{"spec"},
		},
	}, def.Spec.Kind)
	if err != nil {
		return app.ManifestVersionKind{}, fmt.Errorf("invalid schema: %w", err)
	}

	folderScoped := def.Spec.FolderScoped != nil && *def.Spec.FolderScoped
	return app.ManifestVersionKind{
		Kind:             def.Spec.Kind,
		Plural:           def.Spec.Plural,
		Resource:         def.Spec.Plural,
		Scope:            string(resource.NamespacedScope),
		FolderScoped:     &folderScoped,
		Schema:           schema,
		SelectableFields: slices.Clone(v.SelectableFields),
	}, nil
}
