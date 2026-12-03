package manifests

import (
	"testing"

	"github.com/grafana/grafana-app-sdk/app"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xv0alpha1 "github.com/grafana/grafana/apps/x/pkg/apis/xapp/v0alpha1"
)

func apiGroup(namespace, name, title string) xv0alpha1.ApiGroup {
	return xv0alpha1.ApiGroup{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec:       xv0alpha1.ApiGroupSpec{Title: title},
	}
}

func kindDef(namespace, group, kind, plural string) xv0alpha1.KindDefinition {
	return xv0alpha1.KindDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: KindName(plural, group)},
		Spec: xv0alpha1.KindDefinitionSpec{
			Group:  group,
			Kind:   kind,
			Plural: plural,
			Versions: []xv0alpha1.KindDefinitionKindVersion{{
				Name: Version,
				Schema: map[string]any{
					"type":       "object",
					"properties": map[string]any{"title": map[string]any{"type": "string"}},
				},
			}},
		},
	}
}

func kindNames(m *app.ManifestData) []string {
	names := make([]string, 0, len(m.Versions[0].Kinds))
	for _, k := range m.Versions[0].Kinds {
		names = append(names, k.Kind)
	}
	return names
}

func TestBuild(t *testing.T) {
	groups := []xv0alpha1.ApiGroup{
		apiGroup("stacks-2", "inventory", "Inventory"),
		apiGroup("stacks-1", "inventory", ""),
		apiGroup("stacks-1", "empty", "Empty"),
	}
	kinds := []xv0alpha1.KindDefinition{
		kindDef("stacks-1", "inventory", "Widget", "widgets"),
		kindDef("stacks-1", "inventory", "Gadget", "gadgets"),
		kindDef("stacks-2", "inventory", "Part", "parts"),
		kindDef("stacks-1", "missing", "Orphan", "orphans"),
		// Groups are joined within a namespace: stacks-3 has no inventory group.
		kindDef("stacks-3", "inventory", "Stray", "strays"),
	}

	got, errs := Build(groups, kinds)

	require.Len(t, got, 2, "the group without kinds is left out")
	assert.Equal(t, "inventory.stacks-1.x.grafana.app", got[0].Group)
	assert.Equal(t, "inventory.stacks-2.x.grafana.app", got[1].Group)

	assert.Equal(t, "inventory", got[0].AppName)
	assert.Equal(t, "inventory", got[0].AppDisplayName, "an empty title falls back to the name")
	assert.Equal(t, "Inventory", got[1].AppDisplayName)
	assert.Equal(t, Version, got[0].PreferredVersion)
	require.Len(t, got[0].Versions, 1)
	assert.True(t, got[0].Versions[0].Served)

	assert.Equal(t, []string{"Gadget", "Widget"}, kindNames(got[0]), "kinds are sorted")
	assert.Equal(t, []string{"Part"}, kindNames(got[1]))

	for _, m := range got {
		require.NoError(t, m.Validate())
	}

	require.Len(t, errs, 2)
	assert.ErrorContains(t, errs[0], `stacks-1/orphans.missing: api group "missing" not found`)
	assert.ErrorContains(t, errs[1], `stacks-3/strays.inventory: api group "inventory" not found`)
}

func TestBuildDuplicateKind(t *testing.T) {
	groups := []xv0alpha1.ApiGroup{apiGroup("default", "inventory", "Inventory")}
	first := kindDef("default", "inventory", "Widget", "awidgets")
	second := kindDef("default", "inventory", "Widget", "widgets")

	// The winner is the same whichever order the definitions come in.
	for _, kinds := range [][]xv0alpha1.KindDefinition{{first, second}, {second, first}} {
		got, errs := Build(groups, kinds)
		require.Len(t, got, 1)
		require.Len(t, got[0].Versions[0].Kinds, 1)
		assert.Equal(t, "awidgets", got[0].Versions[0].Kinds[0].Resource)
		require.Len(t, errs, 1)
		assert.ErrorContains(t, errs[0], `default/widgets.inventory: kind "Widget" is already declared`)
	}
}

func TestKindManifest(t *testing.T) {
	def := kindDef("default", "inventory", "Widget", "widgets")
	folderScoped := true
	def.Spec.FolderScoped = &folderScoped
	def.Spec.Versions[0].SelectableFields = []string{".spec.title"}

	kind, err := KindManifest(&def)
	require.NoError(t, err)

	assert.Equal(t, "Widget", kind.Kind)
	assert.Equal(t, "widgets", kind.Plural)
	assert.Equal(t, "widgets", kind.Resource)
	assert.Equal(t, "Namespaced", kind.Scope)
	require.NotNil(t, kind.FolderScoped)
	assert.True(t, *kind.FolderScoped)
	assert.Equal(t, []string{".spec.title"}, kind.SelectableFields)

	crd, err := kind.Schema.AsCRDOpenAPI3("Widget")
	require.NoError(t, err)
	require.Contains(t, crd.Properties, "spec")
	assert.Contains(t, crd.Properties["spec"].Value.Properties, "title")
	assert.Equal(t, []string{"spec"}, crd.Required)

	// The stored definition's schema isn't shared with the manifest.
	def.Spec.Versions[0].Schema["properties"].(map[string]any)["title"] = map[string]any{"type": "integer"}
	crd, err = kind.Schema.AsCRDOpenAPI3("Widget")
	require.NoError(t, err)
	assert.True(t, crd.Properties["spec"].Value.Properties["title"].Value.Type.Is("string"))
}

func TestKindManifestDefaultsNotFolderScoped(t *testing.T) {
	def := kindDef("default", "inventory", "Widget", "widgets")
	kind, err := KindManifest(&def)
	require.NoError(t, err)
	// The manifest's own default, a nil FolderScoped, means folder-scoped.
	require.NotNil(t, kind.FolderScoped)
	assert.False(t, *kind.FolderScoped)
}

func TestKindManifestVersions(t *testing.T) {
	for name, versions := range map[string][]string{
		"none":          {},
		"other version": {"v1"},
		"two versions":  {Version, "v1"},
	} {
		t.Run(name, func(t *testing.T) {
			def := kindDef("default", "inventory", "Widget", "widgets")
			def.Spec.Versions = nil
			for _, v := range versions {
				def.Spec.Versions = append(def.Spec.Versions, xv0alpha1.KindDefinitionKindVersion{Name: v, Schema: map[string]any{"type": "object"}})
			}
			_, err := KindManifest(&def)
			assert.ErrorContains(t, err, "exactly one version, v0alpha1, is required")
		})
	}
}
