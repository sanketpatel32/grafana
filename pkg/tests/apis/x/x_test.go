package x

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	xv0alpha1 "github.com/grafana/grafana/apps/x/pkg/apis/xapp/v0alpha1"
	"github.com/grafana/grafana/apps/x/pkg/manifests"
	"github.com/grafana/grafana/pkg/tests/apis"
	"github.com/grafana/grafana/pkg/tests/testinfra"
	"github.com/grafana/grafana/pkg/tests/testsuite"
	"github.com/grafana/grafana/pkg/util/testutil"
)

func TestMain(m *testing.M) {
	testsuite.Run(m)
}

func TestIntegrationXApp(t *testing.T) {
	testutil.SkipIntegrationTestInShortMode(t)

	helper := apis.NewK8sTestHelper(t, testinfra.GrafanaOpts{
		AppModeProduction:      false,
		DisableAnonymous:       true,
		APIServerRuntimeConfig: "x.grafana.app/v0alpha1=true",
	})
	t.Cleanup(func() { helper.Shutdown() })
	ctx := t.Context()

	groupsGVR := xv0alpha1.ApiGroupKind().GroupVersionResource()
	kindsGVR := xv0alpha1.KindDefinitionKind().GroupVersionResource()
	adminGroups := helper.GetResourceClient(apis.ResourceClientArgs{User: helper.Org1.Admin, GVR: groupsGVR})
	adminKinds := helper.GetResourceClient(apis.ResourceClientArgs{User: helper.Org1.Admin, GVR: kindsGVR})
	editorGroups := helper.GetResourceClient(apis.ResourceClientArgs{User: helper.Org1.Editor, GVR: groupsGVR})
	viewerKinds := helper.GetResourceClient(apis.ResourceClientArgs{User: helper.Org1.Viewer, GVR: kindsGVR})
	namespace := adminGroups.Args.Namespace

	t.Run("only admins write definitions", func(t *testing.T) {
		_, err := editorGroups.Resource.Create(ctx, apiGroupObject("inventory"), metav1.CreateOptions{})
		require.Error(t, err)
		assert.True(t, apierrors.IsForbidden(err), "got %v", err)
	})

	_, err := adminGroups.Resource.Create(ctx, apiGroupObject("inventory"), metav1.CreateOptions{})
	require.NoError(t, err)
	_, err = adminKinds.Resource.Create(ctx, kindDefinitionObject("inventory", "Widget", "widgets"), metav1.CreateOptions{})
	require.NoError(t, err)

	t.Run("admission", func(t *testing.T) {
		_, err := adminKinds.Resource.Create(ctx, kindDefinitionObject("missing", "Widget", "widgets"), metav1.CreateOptions{})
		assert.ErrorContains(t, err, `api group "missing" not found`)

		_, err = adminKinds.Resource.Create(ctx, kindDefinitionObject("inventory", "Widget", "gizmos"), metav1.CreateOptions{})
		assert.ErrorContains(t, err, `kind "Widget" is already declared`)

		bad := kindDefinitionObject("inventory", "Gizmo", "gizmos")
		bad.SetName("gizmo")
		_, err = adminKinds.Resource.Create(ctx, bad, metav1.CreateOptions{})
		assert.ErrorContains(t, err, `name must be "gizmos.inventory"`)

		err = adminGroups.Resource.Delete(ctx, "inventory", metav1.DeleteOptions{})
		assert.ErrorContains(t, err, "is used by kind definitions widgets.inventory")
	})

	t.Run("viewers read definitions", func(t *testing.T) {
		list, err := viewerKinds.Resource.List(ctx, metav1.ListOptions{})
		require.NoError(t, err)
		require.Len(t, list.Items, 1)
		assert.Equal(t, "widgets.inventory", list.Items[0].GetName())
	})

	t.Run("stored definitions build a manifest", func(t *testing.T) {
		groupList, err := adminGroups.Resource.List(ctx, metav1.ListOptions{})
		require.NoError(t, err)
		kindList, err := adminKinds.Resource.List(ctx, metav1.ListOptions{})
		require.NoError(t, err)

		got, errs := manifests.Build(fromUnstructured[xv0alpha1.ApiGroup](t, groupList), fromUnstructured[xv0alpha1.KindDefinition](t, kindList))
		require.Empty(t, errs)
		require.Len(t, got, 1)
		assert.Equal(t, "inventory."+namespace+".x.grafana.app", got[0].Group)
		assert.Equal(t, "Inventory", got[0].AppDisplayName)
		require.Len(t, got[0].Versions, 1)
		require.Len(t, got[0].Versions[0].Kinds, 1)
		assert.Equal(t, "Widget", got[0].Versions[0].Kinds[0].Kind)
		require.NoError(t, got[0].Validate())
	})

	t.Run("a group can be deleted once its kinds are", func(t *testing.T) {
		require.NoError(t, adminKinds.Resource.Delete(ctx, "widgets.inventory", metav1.DeleteOptions{}))
		require.NoError(t, adminGroups.Resource.Delete(ctx, "inventory", metav1.DeleteOptions{}))
	})
}

func apiGroupObject(name string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": xv0alpha1.GroupVersion.String(),
		"kind":       "ApiGroup",
		"metadata":   map[string]any{"name": name},
		"spec":       map[string]any{"title": "Inventory"},
	}}
}

func kindDefinitionObject(group, kind, plural string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": xv0alpha1.GroupVersion.String(),
		"kind":       "KindDefinition",
		"metadata":   map[string]any{"name": manifests.KindName(plural, group)},
		"spec": map[string]any{
			"group":  group,
			"kind":   kind,
			"plural": plural,
			"versions": []any{map[string]any{
				"name": manifests.Version,
				"schema": map[string]any{
					"type":       "object",
					"properties": map[string]any{"title": map[string]any{"type": "string"}},
				},
			}},
		},
	}}
}

func fromUnstructured[T any](t *testing.T, list *unstructured.UnstructuredList) []T {
	t.Helper()
	out := make([]T, len(list.Items))
	for i := range list.Items {
		require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &out[i]))
	}
	return out
}
