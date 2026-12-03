// Code generated - EDITING IS FUTILE. DO NOT EDIT.

package v0alpha1

// +k8s:openapi-gen=true
type KindDefinitionstatusOperatorState struct {
	// lastEvaluation is the ResourceVersion last evaluated
	LastEvaluation string `json:"lastEvaluation"`
	// state describes the state of the lastEvaluation.
	// It is limited to three possible states for machine evaluation.
	State KindDefinitionStatusOperatorStateState `json:"state"`
	// descriptiveState is an optional more descriptive state field which has no requirements on format
	DescriptiveState *string `json:"descriptiveState,omitempty"`
	// details contains any extra information that is operator-specific
	Details map[string]interface{} `json:"details,omitempty"`
}

// NewKindDefinitionstatusOperatorState creates a new KindDefinitionstatusOperatorState object.
func NewKindDefinitionstatusOperatorState() *KindDefinitionstatusOperatorState {
	return &KindDefinitionstatusOperatorState{}
}

// OpenAPIModelName returns the OpenAPI model name for KindDefinitionstatusOperatorState.
func (KindDefinitionstatusOperatorState) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.KindDefinitionstatusOperatorState"
}

// +k8s:openapi-gen=true
type KindDefinitionStatus struct {
	// operatorStates is a map of operator ID to operator state evaluations.
	// Any operator which consumes this kind SHOULD add its state evaluation information to this field.
	OperatorStates map[string]KindDefinitionstatusOperatorState `json:"operatorStates,omitempty"`
	// additionalFields is reserved for future use
	AdditionalFields map[string]interface{} `json:"additionalFields,omitempty"`
}

// NewKindDefinitionStatus creates a new KindDefinitionStatus object.
func NewKindDefinitionStatus() *KindDefinitionStatus {
	return &KindDefinitionStatus{}
}

// OpenAPIModelName returns the OpenAPI model name for KindDefinitionStatus.
func (KindDefinitionStatus) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.KindDefinitionStatus"
}

// +k8s:openapi-gen=true
type KindDefinitionStatusOperatorStateState string

const (
	KindDefinitionStatusOperatorStateStateSuccess    KindDefinitionStatusOperatorStateState = "success"
	KindDefinitionStatusOperatorStateStateInProgress KindDefinitionStatusOperatorStateState = "in_progress"
	KindDefinitionStatusOperatorStateStateFailed     KindDefinitionStatusOperatorStateState = "failed"
)

// OpenAPIModelName returns the OpenAPI model name for KindDefinitionStatusOperatorStateState.
func (KindDefinitionStatusOperatorStateState) OpenAPIModelName() string {
	return "com.github.grafana.grafana.apps.x.pkg.apis.xapp.v0alpha1.KindDefinitionStatusOperatorStateState"
}
