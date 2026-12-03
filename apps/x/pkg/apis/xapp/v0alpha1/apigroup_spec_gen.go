// Code generated - EDITING IS FUTILE. DO NOT EDIT.

package v0alpha1

// +k8s:openapi-gen=true
type ApiGroupSpec struct {
	// title is the human-readable name of the group.
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
}

// NewApiGroupSpec creates a new ApiGroupSpec object.
func NewApiGroupSpec() *ApiGroupSpec {
	return &ApiGroupSpec{}
}

// OpenAPIModelName returns the OpenAPI model name for ApiGroupSpec.
func (ApiGroupSpec) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.ApiGroupSpec"
}
