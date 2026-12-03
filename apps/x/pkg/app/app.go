package app

import (
	"context"
	"fmt"

	"github.com/grafana/grafana-app-sdk/app"
	"github.com/grafana/grafana-app-sdk/k8s"
	"github.com/grafana/grafana-app-sdk/operator"
	"github.com/grafana/grafana-app-sdk/simple"
	"k8s.io/klog/v2"

	xv0alpha1 "github.com/grafana/grafana/apps/x/pkg/apis/xapp/v0alpha1"
)

// New builds the x app, which stores the ApiGroup and KindDefinition objects that
// declare runtime API groups. It serves no runtime group itself: the router builds
// them from these objects with manifests.Build.
func New(cfg app.Config) (app.App, error) {
	cfg.KubeConfig.APIPath = "apis"
	registry := k8s.NewClientRegistry(cfg.KubeConfig, k8s.DefaultClientConfig())
	groups, err := xv0alpha1.NewApiGroupClientFromGenerator(registry)
	if err != nil {
		return nil, fmt.Errorf("creating ApiGroup client: %w", err)
	}
	kinds, err := xv0alpha1.NewKindDefinitionClientFromGenerator(registry)
	if err != nil {
		return nil, fmt.Errorf("creating KindDefinition client: %w", err)
	}
	v := &validator{groups: groups, kinds: kinds}

	a, err := simple.NewApp(simple.AppConfig{
		Name:       "x",
		KubeConfig: cfg.KubeConfig,
		InformerConfig: simple.AppInformerConfig{
			InformerOptions: operator.InformerOptions{
				ErrorHandler: func(ctx context.Context, err error) {
					klog.ErrorS(err, "Informer processing error")
				},
			},
		},
		ManagedKinds: []simple.AppManagedKind{
			{
				Kind:      xv0alpha1.ApiGroupKind(),
				Validator: &simple.Validator{ValidateFunc: v.validateApiGroup},
			},
			{
				Kind:      xv0alpha1.KindDefinitionKind(),
				Validator: &simple.Validator{ValidateFunc: v.validateKindDefinition},
			},
		},
	})
	if err != nil {
		return nil, err
	}
	if err := a.ValidateManifest(cfg.ManifestData); err != nil {
		return nil, err
	}
	return a, nil
}
