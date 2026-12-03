package x

import (
	"k8s.io/apiserver/pkg/authorization/authorizer"
	restclient "k8s.io/client-go/rest"

	"github.com/grafana/grafana-app-sdk/app"
	"github.com/grafana/grafana-app-sdk/simple"
	"github.com/grafana/grafana/apps/x/pkg/apis/manifestdata"
	xapp "github.com/grafana/grafana/apps/x/pkg/app"
	appsdkapiserver "github.com/grafana/grafana/pkg/apiserver/appsdk"
)

var (
	_ appsdkapiserver.AppInstaller = (*AppInstaller)(nil)
)

// AppInstaller installs x.grafana.app, which stores the definitions of runtime API
// groups. Its only version is not served by default; enable it with
// [grafana-apiserver] runtime_config = x.grafana.app/v0alpha1=true.
type AppInstaller struct {
	appsdkapiserver.AppInstaller
}

func (a *AppInstaller) GetAuthorizer() authorizer.Authorizer {
	return xapp.GetAuthorizer()
}

func RegisterAppInstaller() (*AppInstaller, error) {
	provider := simple.NewAppProvider(manifestdata.LocalManifest(), nil, xapp.New)
	appConfig := app.Config{
		KubeConfig:   restclient.Config{}, // this will be overridden by the installer's InitializeApp method
		ManifestData: *manifestdata.LocalManifest().ManifestData,
	}
	i, err := appsdkapiserver.NewDefaultAppInstaller(provider, appConfig, manifestdata.NewGoTypeAssociator())
	if err != nil {
		return nil, err
	}
	return &AppInstaller{AppInstaller: i}, nil
}
