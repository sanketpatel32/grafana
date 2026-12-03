package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/grafana/grafana-app-sdk/app"
	"github.com/grafana/grafana-app-sdk/resource"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation"

	xv0alpha1 "github.com/grafana/grafana/apps/x/pkg/apis/xapp/v0alpha1"
	"github.com/grafana/grafana/apps/x/pkg/manifests"
)

const (
	// maxActionLength is the length of the RBAC action column. Each declared kind's
	// actions are <group>/<plural>:<verb>.
	maxActionLength = 190
	// longestVerb is the longest verb in the actions of the declared kinds' roles.
	longestVerb = "delete"
)

var kindNamePattern = regexp.MustCompile(`^[A-Z][a-zA-Z0-9]{0,62}$`)

type apiGroupGetter interface {
	Get(ctx context.Context, id resource.Identifier) (*xv0alpha1.ApiGroup, error)
}

type kindDefinitionLister interface {
	ListAll(ctx context.Context, namespace string, opts resource.ListOptions) (*xv0alpha1.KindDefinitionList, error)
}

type validator struct {
	groups apiGroupGetter
	kinds  kindDefinitionLister
}

func (v *validator) validateApiGroup(ctx context.Context, req *app.AdmissionRequest) error {
	if req.Action == resource.AdmissionActionDelete {
		old, ok := req.OldObject.(*xv0alpha1.ApiGroup)
		if !ok {
			return fmt.Errorf("expected ApiGroup, got %T", req.OldObject)
		}
		return v.validateApiGroupDelete(ctx, old)
	}

	obj, ok := req.Object.(*xv0alpha1.ApiGroup)
	if !ok {
		return fmt.Errorf("expected ApiGroup, got %T", req.Object)
	}
	return validateApiGroupFields(obj)
}

func validateApiGroupFields(obj *xv0alpha1.ApiGroup) error {
	if errs := validation.IsDNS1123Label(obj.Name); len(errs) > 0 {
		return fmt.Errorf("name %q must be a DNS label: %s", obj.Name, strings.Join(errs, "; "))
	}
	group := manifests.GroupName(obj.Name, obj.Namespace)
	if errs := validation.IsDNS1123Subdomain(group); len(errs) > 0 {
		return fmt.Errorf("group %q is invalid: %s", group, strings.Join(errs, "; "))
	}
	if strings.TrimSpace(obj.Spec.Title) == "" {
		return errors.New("spec.title is required")
	}
	return nil
}

func (v *validator) validateApiGroupDelete(ctx context.Context, old *xv0alpha1.ApiGroup) error {
	list, err := v.kinds.ListAll(ctx, old.Namespace, resource.ListOptions{})
	if err != nil {
		return fmt.Errorf("listing kind definitions: %w", err)
	}
	var used []string
	for _, def := range list.Items {
		if def.Spec.Group == old.Name {
			used = append(used, def.Name)
		}
	}
	if len(used) > 0 {
		return fmt.Errorf("api group %q is used by kind definitions %s; delete them first", old.Name, strings.Join(used, ", "))
	}
	return nil
}

func (v *validator) validateKindDefinition(ctx context.Context, req *app.AdmissionRequest) error {
	obj, ok := req.Object.(*xv0alpha1.KindDefinition)
	if !ok {
		return fmt.Errorf("expected KindDefinition, got %T", req.Object)
	}
	if req.Action == resource.AdmissionActionUpdate {
		old, ok := req.OldObject.(*xv0alpha1.KindDefinition)
		if !ok {
			return fmt.Errorf("expected KindDefinition, got %T", req.OldObject)
		}
		// The router serves objects of the declared kind by its group and plural,
		// so changing them would strand the stored objects.
		if old.Spec.Group != obj.Spec.Group || old.Spec.Kind != obj.Spec.Kind || old.Spec.Plural != obj.Spec.Plural {
			return errors.New("spec.group, spec.kind and spec.plural can't be changed")
		}
	}

	if err := validateKindDefinitionFields(obj); err != nil {
		return err
	}

	if _, err := v.groups.Get(ctx, resource.Identifier{Namespace: obj.Namespace, Name: obj.Spec.Group}); err != nil {
		if apierrors.IsNotFound(err) {
			return fmt.Errorf("api group %q not found", obj.Spec.Group)
		}
		return fmt.Errorf("getting api group %q: %w", obj.Spec.Group, err)
	}

	list, err := v.kinds.ListAll(ctx, obj.Namespace, resource.ListOptions{})
	if err != nil {
		return fmt.Errorf("listing kind definitions: %w", err)
	}
	for _, def := range list.Items {
		if def.Name != obj.Name && def.Spec.Group == obj.Spec.Group && def.Spec.Kind == obj.Spec.Kind {
			return fmt.Errorf("kind %q is already declared in api group %q by %s", obj.Spec.Kind, obj.Spec.Group, def.Name)
		}
	}
	return nil
}

func validateKindDefinitionFields(obj *xv0alpha1.KindDefinition) error {
	spec := obj.Spec
	if errs := validation.IsDNS1123Label(spec.Group); len(errs) > 0 {
		return fmt.Errorf("spec.group %q must be a DNS label: %s", spec.Group, strings.Join(errs, "; "))
	}
	if !kindNamePattern.MatchString(spec.Kind) {
		return fmt.Errorf("spec.kind %q must match %s", spec.Kind, kindNamePattern)
	}
	if errs := validation.IsDNS1123Label(spec.Plural); len(errs) > 0 {
		return fmt.Errorf("spec.plural %q must be a DNS label: %s", spec.Plural, strings.Join(errs, "; "))
	}
	if want := manifests.KindName(spec.Plural, spec.Group); obj.Name != want {
		return fmt.Errorf("name must be %q (<spec.plural>.<spec.group>)", want)
	}
	group := manifests.GroupName(spec.Group, obj.Namespace)
	if n := len(actionFor(group, spec.Plural)); n > maxActionLength {
		return fmt.Errorf("group %q and plural %q are too long: their RBAC actions would be %d characters, over %d", group, spec.Plural, n, maxActionLength)
	}

	kind, err := manifests.KindManifest(obj)
	if err != nil {
		return err
	}
	if _, err := kind.Schema.AsCRDOpenAPI3(kind.Kind); err != nil {
		return fmt.Errorf("invalid schema: %w", err)
	}
	// Validate the kind as the router will see it, in a manifest of its own.
	manifest := app.ManifestData{
		AppName:          spec.Group,
		Group:            group,
		PreferredVersion: manifests.Version,
		Versions:         []app.ManifestVersion{{Name: manifests.Version, Served: true, Kinds: []app.ManifestVersionKind{kind}}},
	}
	if err := manifest.Validate(); err != nil {
		return err
	}
	return nil
}

func actionFor(group, plural string) string {
	return group + "/" + plural + ":" + longestVerb
}
