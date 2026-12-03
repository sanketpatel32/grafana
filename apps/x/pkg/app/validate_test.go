package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/grafana/grafana-app-sdk/app"
	"github.com/grafana/grafana-app-sdk/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	xv0alpha1 "github.com/grafana/grafana/apps/x/pkg/apis/xapp/v0alpha1"
	"github.com/grafana/grafana/apps/x/pkg/manifests"
)

type fakeStore struct {
	groups  map[resource.Identifier]*xv0alpha1.ApiGroup
	kinds   []xv0alpha1.KindDefinition
	listErr error
}

func (f *fakeStore) Get(_ context.Context, id resource.Identifier) (*xv0alpha1.ApiGroup, error) {
	if g, ok := f.groups[id]; ok {
		return g, nil
	}
	return nil, apierrors.NewNotFound(schema.GroupResource{Group: xv0alpha1.APIGroup, Resource: "apigroups"}, id.Name)
}

func (f *fakeStore) ListAll(_ context.Context, namespace string, _ resource.ListOptions) (*xv0alpha1.KindDefinitionList, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	list := &xv0alpha1.KindDefinitionList{}
	for _, k := range f.kinds {
		if k.Namespace == namespace {
			list.Items = append(list.Items, k)
		}
	}
	return list, nil
}

func newValidator(store *fakeStore) *validator {
	return &validator{groups: store, kinds: store}
}

func storeWithGroup(namespace, name string) *fakeStore {
	g := group(namespace, name)
	return &fakeStore{groups: map[resource.Identifier]*xv0alpha1.ApiGroup{
		{Namespace: namespace, Name: name}: g,
	}}
}

func group(namespace, name string) *xv0alpha1.ApiGroup {
	return &xv0alpha1.ApiGroup{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec:       xv0alpha1.ApiGroupSpec{Title: "Inventory"},
	}
}

func kindDef(namespace, group, kind, plural string) *xv0alpha1.KindDefinition {
	return &xv0alpha1.KindDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: manifests.KindName(plural, group)},
		Spec: xv0alpha1.KindDefinitionSpec{
			Group:  group,
			Kind:   kind,
			Plural: plural,
			Versions: []xv0alpha1.KindDefinitionKindVersion{{
				Name: manifests.Version,
				Schema: map[string]any{
					"type":       "object",
					"properties": map[string]any{"title": map[string]any{"type": "string"}},
				},
			}},
		},
	}
}

func TestValidateApiGroup(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(*xv0alpha1.ApiGroup)
		wantErr string
	}{
		"valid": {},
		"name with dots": {
			mutate:  func(g *xv0alpha1.ApiGroup) { g.Name = "a.b" },
			wantErr: "must be a DNS label",
		},
		"name with capitals": {
			mutate:  func(g *xv0alpha1.ApiGroup) { g.Name = "Inventory" },
			wantErr: "must be a DNS label",
		},
		"longest name and namespace": {
			mutate: func(g *xv0alpha1.ApiGroup) {
				g.Name = strings.Repeat("a", 15)
				g.Namespace = strings.Repeat("b", 63)
			},
		},
		"name too long": {
			mutate:  func(g *xv0alpha1.ApiGroup) { g.Name = strings.Repeat("a", 16) },
			wantErr: "must be at most 15 characters",
		},
		"missing title": {
			mutate:  func(g *xv0alpha1.ApiGroup) { g.Spec.Title = " " },
			wantErr: "spec.title is required",
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := group("stacks-1", "inventory")
			if tc.mutate != nil {
				tc.mutate(g)
			}
			err := newValidator(&fakeStore{}).validateApiGroup(t.Context(), &app.AdmissionRequest{
				Action: resource.AdmissionActionCreate,
				Object: g,
			})
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestValidateApiGroupDelete(t *testing.T) {
	store := &fakeStore{kinds: []xv0alpha1.KindDefinition{
		*kindDef("stacks-1", "inventory", "Widget", "widgets"),
		*kindDef("stacks-1", "other", "Part", "parts"),
		*kindDef("stacks-2", "unused", "Part", "parts"),
	}}
	v := newValidator(store)
	del := func(name string) error {
		return v.validateApiGroup(t.Context(), &app.AdmissionRequest{
			Action:    resource.AdmissionActionDelete,
			OldObject: group("stacks-1", name),
		})
	}

	assert.ErrorContains(t, del("inventory"), `api group "inventory" is used by kind definitions widgets.inventory`)
	assert.NoError(t, del("unused"), "a group of the same name in another namespace doesn't count")

	store.listErr = errors.New("boom")
	assert.ErrorContains(t, del("unused"), "listing kind definitions: boom")
}

func TestValidateKindDefinition(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate func(*xv0alpha1.KindDefinition)
		// storedGroup is the ApiGroup in the definition's namespace; inventory if empty.
		storedGroup string
		wantErr     string
	}{
		"valid": {},
		"group not a DNS label": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Spec.Group = "In_ventory"; k.Name = "widgets.In_ventory" },
			wantErr: "spec.group",
		},
		"kind not capitalized": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Spec.Kind = "widget" },
			wantErr: "spec.kind",
		},
		"plural not a DNS label": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Spec.Plural = "Widgets"; k.Name = "Widgets.inventory" },
			wantErr: "spec.plural",
		},
		"name doesn't match": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Name = "widget" },
			wantErr: `name must be "widgets.inventory"`,
		},
		"missing group": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Spec.Group = "missing"; k.Name = "widgets.missing" },
			wantErr: `api group "missing" not found`,
		},
		"wrong version": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Spec.Versions[0].Name = "v1" },
			wantErr: "exactly one version, v0alpha1, is required",
		},
		"invalid schema": {
			mutate: func(k *xv0alpha1.KindDefinition) {
				k.Spec.Versions[0].Schema = map[string]any{"type": "object", "properties": "nope"}
			},
			wantErr: "invalid schema",
		},
		"schema with an unresolvable reference": {
			mutate: func(k *xv0alpha1.KindDefinition) {
				k.Spec.Versions[0].Schema = map[string]any{"$ref": "#/components/schemas/missing"}
			},
			wantErr: "invalid schema",
		},
		"longest names": {
			// The longest RBAC action, <group>/<plural>:delete, is 132 characters.
			mutate: func(k *xv0alpha1.KindDefinition) {
				k.Namespace = strings.Repeat("b", 63)
				k.Spec.Group = strings.Repeat("a", 15)
				k.Spec.Kind = "K" + strings.Repeat("k", 30)
				k.Spec.Plural = strings.Repeat("c", 31)
				k.Name = manifests.KindName(k.Spec.Plural, k.Spec.Group)
			},
			storedGroup: strings.Repeat("a", 15),
		},
		"group too long": {
			mutate: func(k *xv0alpha1.KindDefinition) {
				k.Spec.Group = strings.Repeat("a", 16)
				k.Name = manifests.KindName(k.Spec.Plural, k.Spec.Group)
			},
			wantErr: "spec.group \"aaaaaaaaaaaaaaaa\" must be at most 15 characters",
		},
		"kind too long": {
			mutate:  func(k *xv0alpha1.KindDefinition) { k.Spec.Kind = "K" + strings.Repeat("k", 31) },
			wantErr: "must be at most 31 characters",
		},
		"plural too long": {
			mutate: func(k *xv0alpha1.KindDefinition) {
				k.Spec.Plural = strings.Repeat("c", 32)
				k.Name = manifests.KindName(k.Spec.Plural, k.Spec.Group)
			},
			wantErr: "must be at most 31 characters",
		},
	} {
		t.Run(name, func(t *testing.T) {
			k := kindDef("stacks-1", "inventory", "Widget", "widgets")
			if tc.mutate != nil {
				tc.mutate(k)
			}
			storedGroup := tc.storedGroup
			if storedGroup == "" {
				storedGroup = "inventory"
			}
			store := storeWithGroup(k.Namespace, storedGroup)
			err := newValidator(store).validateKindDefinition(t.Context(), &app.AdmissionRequest{
				Action: resource.AdmissionActionCreate,
				Object: k,
			})
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestValidateKindDefinitionDuplicateKind(t *testing.T) {
	store := storeWithGroup("stacks-1", "inventory")
	store.kinds = []xv0alpha1.KindDefinition{*kindDef("stacks-1", "inventory", "Widget", "widgets")}
	v := newValidator(store)

	err := v.validateKindDefinition(t.Context(), &app.AdmissionRequest{
		Action: resource.AdmissionActionCreate,
		Object: kindDef("stacks-1", "inventory", "Widget", "gizmos"),
	})
	assert.ErrorContains(t, err, `kind "Widget" is already declared in api group "inventory" by widgets.inventory`)

	// Updating the definition that declares the kind isn't a duplicate of itself.
	existing := kindDef("stacks-1", "inventory", "Widget", "widgets")
	err = v.validateKindDefinition(t.Context(), &app.AdmissionRequest{
		Action:    resource.AdmissionActionUpdate,
		Object:    existing,
		OldObject: kindDef("stacks-1", "inventory", "Widget", "widgets"),
	})
	assert.NoError(t, err)
}

func TestValidateKindDefinitionUpdate(t *testing.T) {
	store := storeWithGroup("stacks-1", "inventory")
	v := newValidator(store)
	old := kindDef("stacks-1", "inventory", "Widget", "widgets")

	changed := kindDef("stacks-1", "inventory", "Gizmo", "widgets")
	err := v.validateKindDefinition(t.Context(), &app.AdmissionRequest{
		Action:    resource.AdmissionActionUpdate,
		Object:    changed,
		OldObject: old,
	})
	assert.ErrorContains(t, err, "can't be changed")

	schemaChange := kindDef("stacks-1", "inventory", "Widget", "widgets")
	schemaChange.Spec.Versions[0].Schema = map[string]any{"type": "object"}
	err = v.validateKindDefinition(t.Context(), &app.AdmissionRequest{
		Action:    resource.AdmissionActionUpdate,
		Object:    schemaChange,
		OldObject: old,
	})
	assert.NoError(t, err)
}
