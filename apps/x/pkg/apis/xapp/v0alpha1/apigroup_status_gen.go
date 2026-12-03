// Code generated - EDITING IS FUTILE. DO NOT EDIT.

package v0alpha1

// +k8s:openapi-gen=true
type ApiGroupstatusOperatorState struct {
	// lastEvaluation is the ResourceVersion last evaluated
	LastEvaluation string `json:"lastEvaluation"`
	// state describes the state of the lastEvaluation.
	// It is limited to three possible states for machine evaluation.
	State ApiGroupStatusOperatorStateState `json:"state"`
	// descriptiveState is an optional more descriptive state field which has no requirements on format
	DescriptiveState *string `json:"descriptiveState,omitempty"`
	// details contains any extra information that is operator-specific
	Details map[string]interface{} `json:"details,omitempty"`
}

// NewApiGroupstatusOperatorState creates a new ApiGroupstatusOperatorState object.
func NewApiGroupstatusOperatorState() *ApiGroupstatusOperatorState {
	return &ApiGroupstatusOperatorState{}
}

// OpenAPIModelName returns the OpenAPI model name for ApiGroupstatusOperatorState.
func (ApiGroupstatusOperatorState) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.ApiGroupstatusOperatorState"
}

// +k8s:openapi-gen=true
type ApiGroupStatus struct {
	// operatorStates is a map of operator ID to operator state evaluations.
	// Any operator which consumes this kind SHOULD add its state evaluation information to this field.
	OperatorStates map[string]ApiGroupstatusOperatorState `json:"operatorStates,omitempty"`
	// additionalFields is reserved for future use
	AdditionalFields map[string]interface{} `json:"additionalFields,omitempty"`
}

// NewApiGroupStatus creates a new ApiGroupStatus object.
func NewApiGroupStatus() *ApiGroupStatus {
	return &ApiGroupStatus{}
}

// OpenAPIModelName returns the OpenAPI model name for ApiGroupStatus.
func (ApiGroupStatus) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.ApiGroupStatus"
}

// +k8s:openapi-gen=true
type ApiGroupStatusOperatorStateState string

const (
	ApiGroupStatusOperatorStateStateSuccess    ApiGroupStatusOperatorStateState = "success"
	ApiGroupStatusOperatorStateStateInProgress ApiGroupStatusOperatorStateState = "in_progress"
	ApiGroupStatusOperatorStateStateFailed     ApiGroupStatusOperatorStateState = "failed"
)

// OpenAPIModelName returns the OpenAPI model name for ApiGroupStatusOperatorStateState.
func (ApiGroupStatusOperatorStateState) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.ApiGroupStatusOperatorStateState"
}
