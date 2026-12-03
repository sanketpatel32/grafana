package kinds

// An ApiGroup declares a runtime API group, <name>.<namespace>.x.grafana.app,
// served only in its own namespace. Its kinds are the KindDefinitions that name it.
// Its name is a DNS label of at most 15 characters.
apiGroupKind: {
	kind:         "ApiGroup"
	pluralName:   "ApiGroups"
	scope:        "Namespaced"
	folderScoped: false
	validation: operations: ["CREATE", "UPDATE", "DELETE"]
}

apiGroupv0alpha1: apiGroupKind & {
	schema: {
		spec: {
			// title is the human-readable name of the group.
			title:        string
			description?: string
		}
	}
}
