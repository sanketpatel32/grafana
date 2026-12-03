package kinds

// A KindDefinition declares a kind in the runtime API group of the ApiGroup it names.
// Its name must be <plural>.<group>, so a plural is unique within its group.
// Declared kinds are always namespaced.
kindDefinitionKind: {
	kind:         "KindDefinition"
	pluralName:   "KindDefinitions"
	scope:        "Namespaced"
	folderScoped: false
	validation: operations: ["CREATE", "UPDATE"]
}

kindDefinitionv0alpha1: kindDefinitionKind & {
	schema: {
		spec: {
			// group is the name of an ApiGroup in the same namespace.
			// It is a DNS label of at most 15 characters.
			group: string
			// kind is the declared kind's name, such as Widget. At most 31 characters.
			kind: string
			// plural is the lowercase resource name in the API path, such as widgets.
			// It is a DNS label of at most 31 characters.
			plural: string
			// folderScoped places objects of the declared kind in folders.
			folderScoped?: bool
			// versions the declared kind serves. Only v0alpha1 is supported for now.
			versions: [...#KindVersion]
		}
	}
}

#KindVersion: {
	// name is the version name. Only v0alpha1 is supported for now.
	name: string
	// schema is the OpenAPI v3 schema of the declared kind's spec.
	schema: {...}
	// selectableFields are JSON paths in the object usable as field selectors.
	selectableFields?: [...string]
}
