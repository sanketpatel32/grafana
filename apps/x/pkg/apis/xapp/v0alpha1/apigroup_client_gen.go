package v0alpha1

import (
	"context"

	"github.com/grafana/grafana-app-sdk/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ApiGroupClient struct {
	client *resource.TypedClient[*ApiGroup, *ApiGroupList]
}

func NewApiGroupClient(client resource.Client) *ApiGroupClient {
	return &ApiGroupClient{
		client: resource.NewTypedClient[*ApiGroup, *ApiGroupList](client, ApiGroupKind()),
	}
}

func NewApiGroupClientFromGenerator(generator resource.ClientGenerator) (*ApiGroupClient, error) {
	c, err := generator.ClientFor(ApiGroupKind())
	if err != nil {
		return nil, err
	}
	return NewApiGroupClient(c), nil
}

func (c *ApiGroupClient) Get(ctx context.Context, identifier resource.Identifier) (*ApiGroup, error) {
	return c.client.Get(ctx, identifier)
}

func (c *ApiGroupClient) List(ctx context.Context, namespace string, opts resource.ListOptions) (*ApiGroupList, error) {
	return c.client.List(ctx, namespace, opts)
}

func (c *ApiGroupClient) ListAll(ctx context.Context, namespace string, opts resource.ListOptions) (*ApiGroupList, error) {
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

func (c *ApiGroupClient) Create(ctx context.Context, obj *ApiGroup, opts resource.CreateOptions) (*ApiGroup, error) {
	// Make sure apiVersion and kind are set
	obj.APIVersion = GroupVersion.Identifier()
	obj.Kind = ApiGroupKind().Kind()
	return c.client.Create(ctx, obj, opts)
}

func (c *ApiGroupClient) Update(ctx context.Context, obj *ApiGroup, opts resource.UpdateOptions) (*ApiGroup, error) {
	return c.client.Update(ctx, obj, opts)
}

func (c *ApiGroupClient) Patch(ctx context.Context, identifier resource.Identifier, req resource.PatchRequest, opts resource.PatchOptions) (*ApiGroup, error) {
	return c.client.Patch(ctx, identifier, req, opts)
}

func (c *ApiGroupClient) UpdateStatus(ctx context.Context, identifier resource.Identifier, newStatus ApiGroupStatus, opts resource.UpdateOptions) (*ApiGroup, error) {
	return c.client.Update(ctx, &ApiGroup{
		TypeMeta: metav1.TypeMeta{
			Kind:       ApiGroupKind().Kind(),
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

func (c *ApiGroupClient) Delete(ctx context.Context, identifier resource.Identifier, opts resource.DeleteOptions) error {
	return c.client.Delete(ctx, identifier, opts)
}
