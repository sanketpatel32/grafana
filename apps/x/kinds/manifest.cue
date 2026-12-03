package kinds

manifest: {
	appName:       "xapp"
	groupOverride: "x.grafana.app"

	versions: {
		"v0alpha1": v0alpha1
	}
	extraPermissions: {
		accessKinds: []
	}
	roles: {}
}

v0alpha1: {
	kinds: [apiGroupv0alpha1, kindDefinitionv0alpha1]
	// Not served by default. Enable with:
	//   [grafana-apiserver]
	//   runtime_config = x.grafana.app/v0alpha1=true
	served: false
	codegen: {
		ts: {
			enabled: false
		}
		go: {
			enabled: true
		}
	}
}
