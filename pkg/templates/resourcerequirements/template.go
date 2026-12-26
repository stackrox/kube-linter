package resourcerequirements

import (
	"fmt"
	"maps"
	"slices"

	"golang.stackrox.io/kube-linter/pkg/check"
	"golang.stackrox.io/kube-linter/pkg/config"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/objectkinds"
	"golang.stackrox.io/kube-linter/pkg/templates"
	"golang.stackrox.io/kube-linter/pkg/templates/resourcerequirements/internal/params"
	"golang.stackrox.io/kube-linter/pkg/templates/util"
	v1 "k8s.io/api/core/v1"
)

const templateKey = "resource-requests-exceed-limits"

func init() {
	templates.Register(check.Template{
		HumanName:   "Resource Requests Exceed Limits",
		Key:         templateKey,
		Description: "Flag containers with resource requests greater than their corresponding limits.",
		SupportedObjectKinds: config.ObjectKindsDesc{
			ObjectKinds: []string{objectkinds.DeploymentLike},
		},
		Parameters:             params.ParamDescs,
		ParseAndValidateParams: params.ParseAndValidate,
		Instantiate: params.WrapInstantiateFunc(func(_ params.Params) (check.Func, error) {
			return util.PerContainerCheck(checkResourceRequirements), nil
		}),
	})
}

func checkResourceRequirements(container *v1.Container) []diagnostic.Diagnostic {
	var results []diagnostic.Diagnostic
	for _, name := range slices.Sorted(maps.Keys(container.Resources.Requests)) {
		request := container.Resources.Requests[name]
		limit, hasLimit := container.Resources.Limits[name]
		// An omitted limit is not equivalent to an explicit limit of zero.
		if !hasLimit || request.Cmp(limit) <= 0 {
			continue
		}

		results = append(results, diagnostic.Diagnostic{
			Message: fmt.Sprintf("container %q has %s request %s greater than its limit %s",
				container.Name, name, request.String(), limit.String()),
		})
	}
	return results
}
