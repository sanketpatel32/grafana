package v0alpha1

import (
	"context"

	"github.com/grafana/grafana-app-sdk/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type KindDefinitionClient struct {
	client *resource.TypedClient[*KindDefinition, *KindDefinitionList]
}

func NewKindDefinitionClient(client resource.Client) *KindDefinitionClient {
	return &KindDefinitionClient{
		client: resource.NewTypedClient[*KindDefinition, *KindDefinitionList](client, KindDefinitionKind()),
	}
}

func NewKindDefinitionClientFromGenerator(generator resource.ClientGenerator) (*KindDefinitionClient, error) {
	c, err := generator.ClientFor(KindDefinitionKind())
	if err != nil {
		return nil, err
	}
	return NewKindDefinitionClient(c), nil
}

func (c *KindDefinitionClient) Get(ctx context.Context, identifier resource.Identifier) (*KindDefinition, error) {
	return c.client.Get(ctx, identifier)
}

func (c *KindDefinitionClient) List(ctx context.Context, namespace string, opts resource.ListOptions) (*KindDefinitionList, error) {
	return c.client.List(ctx, namespace, opts)
}

func (c *KindDefinitionClient) ListAll(ctx context.Context, namespace string, opts resource.ListOptions) (*KindDefinitionList, error) {
	resp, err := c.client.List(ctx, namespace, resource.ListOptions{
		ResourceVersion: opts.ResourceVersion,
		Limit:           opts.Limit,
		LabelFilters:    opts.LabelFilters,
		FieldSelectors:  opts.FieldSelectors,
	})
	if err != nil {
		return nil, err
	}
	for resp.GetContinue() != "" {
		page, err := c.client.List(ctx, namespace, resource.ListOptions{
			Continue:        resp.GetContinue(),
			ResourceVersion: opts.ResourceVersion,
			Limit:           opts.Limit,
			LabelFilters:    opts.LabelFilters,
			FieldSelectors:  opts.FieldSelectors,
		})
		if err != nil {
			return nil, err
		}
		resp.SetContinue(page.GetContinue())
		resp.SetResourceVersion(page.GetResourceVersion())
		resp.SetItems(append(resp.GetItems(), page.GetItems()...))
	}
	return resp, nil
}

func (c *KindDefinitionClient) Create(ctx context.Context, obj *KindDefinition, opts resource.CreateOptions) (*KindDefinition, error) {
	// Make sure apiVersion and kind are set
	obj.APIVersion = GroupVersion.Identifier()
	obj.Kind = KindDefinitionKind().Kind()
	return c.client.Create(ctx, obj, opts)
}

func (c *KindDefinitionClient) Update(ctx context.Context, obj *KindDefinition, opts resource.UpdateOptions) (*KindDefinition, error) {
	return c.client.Update(ctx, obj, opts)
}

func (c *KindDefinitionClient) Patch(ctx context.Context, identifier resource.Identifier, req resource.PatchRequest, opts resource.PatchOptions) (*KindDefinition, error) {
	return c.client.Patch(ctx, identifier, req, opts)
}

func (c *KindDefinitionClient) UpdateStatus(ctx context.Context, identifier resource.Identifier, newStatus KindDefinitionStatus, opts resource.UpdateOptions) (*KindDefinition, error) {
	return c.client.Update(ctx, &KindDefinition{
		TypeMeta: metav1.TypeMeta{
			Kind:       KindDefinitionKind().Kind(),
			APIVersion: GroupVersion.Identifier(),
		},
		ObjectMeta: metav1.ObjectMeta{
			ResourceVersion: opts.ResourceVersion,
			Namespace:       identifier.Namespace,
			Name:            identifier.Name,
		},
		Status: newStatus,
	}, resource.UpdateOptions{
		Subresource:     "status",
		ResourceVersion: opts.ResourceVersion,
	})
}

func (c *KindDefinitionClient) Delete(ctx context.Context, identifier resource.Identifier, opts resource.DeleteOptions) error {
	return c.client.Delete(ctx, identifier, opts)
}
