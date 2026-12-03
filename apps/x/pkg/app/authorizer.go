package app

import (
	"context"

	authlib "github.com/grafana/authlib/types"
	"k8s.io/apiserver/pkg/authorization/authorizer"

	"github.com/grafana/grafana/pkg/apimachinery/identity"
)

// GetAuthorizer lets viewers read definitions and only admins change them: a
// definition adds an API group and its roles to the whole namespace.
func GetAuthorizer() authorizer.Authorizer {
	return authorizer.AuthorizerFunc(func(
		ctx context.Context, attr authorizer.Attributes,
	) (authorizer.Decision, string, error) {
		if !attr.IsResourceRequest() {
			return authorizer.DecisionNoOpinion, "", nil
		}

		user, err := identity.GetRequester(ctx)
		if err != nil {
			return authorizer.DecisionDeny, "valid user is required", err
		}
		if identity.IsServiceIdentityAuth(user) {
			return authorizer.DecisionAllow, "", nil
		}

		switch attr.GetVerb() {
		case "get", "list", "watch":
			if user.HasRole(authlib.RoleViewer) {
				return authorizer.DecisionAllow, "", nil
			}
			return authorizer.DecisionDeny, "viewer role is required", nil
		}
		if user.HasRole(authlib.RoleAdmin) {
			return authorizer.DecisionAllow, "", nil
		}
		return authorizer.DecisionDeny, "admin role is required", nil
	})
}
