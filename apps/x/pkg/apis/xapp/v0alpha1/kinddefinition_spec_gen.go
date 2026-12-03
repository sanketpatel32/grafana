// Code generated - EDITING IS FUTILE. DO NOT EDIT.

package v0alpha1

// +k8s:openapi-gen=true
type KindDefinitionKindVersion struct {
	// name is the version name. Only v0alpha1 is supported for now.
	Name string `json:"name"`
	// schema is the OpenAPI v3 schema of the declared kind's spec.
	Schema map[string]interface{} `json:"schema"`
	// selectableFields are JSON paths in the object usable as field selectors.
	SelectableFields []string `json:"selectableFields,omitempty"`
}

// NewKindDefinitionKindVersion creates a new KindDefinitionKindVersion object.
func NewKindDefinitionKindVersion() *KindDefinitionKindVersion {
	return &KindDefinitionKindVersion{
		Schema: map[string]interface{}{},
	}
}

// OpenAPIModelName returns the OpenAPI model name for KindDefinitionKindVersion.
func (KindDefinitionKindVersion) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.KindDefinitionKindVersion"
}

// +k8s:openapi-gen=true
type KindDefinitionSpec struct {
	// group is the name of an ApiGroup in the same namespace.
	// It is a DNS label of at most 15 characters.
	Group string `json:"group"`
	// kind is the declared kind's name, such as Widget. At most 31 characters.
	Kind string `json:"kind"`
	// plural is the lowercase resource name in the API path, such as widgets.
	// It is a DNS label of at most 31 characters.
	Plural string `json:"plural"`
	// folderScoped places objects of the declared kind in folders.
	FolderScoped *bool `json:"folderScoped,omitempty"`
	// versions the declared kind serves. Only v0alpha1 is supported for now.
	Versions []KindDefinitionKindVersion `json:"versions"`
}

// NewKindDefinitionSpec creates a new KindDefinitionSpec object.
func NewKindDefinitionSpec() *KindDefinitionSpec {
	return &KindDefinitionSpec{
		Versions: []KindDefinitionKindVersion{},
	}
}

// OpenAPIModelName returns the OpenAPI model name for KindDefinitionSpec.
func (KindDefinitionSpec) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.KindDefinitionSpec"
}
