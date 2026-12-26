package seccompprofile

import (
	"fmt"

	v1 "k8s.io/api/core/v1"

	"golang.stackrox.io/kube-linter/pkg/check"
	"golang.stackrox.io/kube-linter/pkg/checkregistry"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/extract"
	"golang.stackrox.io/kube-linter/pkg/lintcontext"
	"golang.stackrox.io/kube-linter/pkg/objectkinds"
	"golang.stackrox.io/kube-linter/pkg/templates"
	"golang.stackrox.io/kube-linter/pkg/templates/seccompprofile/internal/params"
	"golang.stackrox.io/kube-linter/pkg/templates/util"
)

const templateKey = "seccomp-profile"

func init() {
	templates.Register(checkregistry.Template{
		Key:             templateKey,
		HumanName:       "Seccomp Profile",
		Description:     "Flag pods and containers that do not set a seccomp profile of RuntimeDefault or Localhost",
		SupportedObjectKinds: objectkinds.DeploymentLike,
		Parameters:      params.ParamDescs,
		ParseAndValidateParams: util.WrapParseAndValidateParams(params.ParseAndValidate),
		Instantiate: func(_ map[string]interface{}) (check.Func, error) {
			return func(lintCtx lintcontext.LintContext, object lintcontext.Object) []diagnostic.Diagnostic {
				podSpec, found := extract.PodSpec(object.K8sObject)
				if !found {
					return nil
				}
				podProfile := seccompType(podSpec.SecurityContext)
				var diagnostics []diagnostic.Diagnostic
				for _, container := range append(podSpec.InitContainers, podSpec.Containers...) {
					profile := podProfile
					if container.SecurityContext != nil && container.SecurityContext.SeccompProfile != nil {
						profile = container.SecurityContext.SeccompProfile.Type
					}
					if profile == v1.SeccompProfileTypeRuntimeDefault || profile == v1.SeccompProfileTypeLocalhost {
						continue
					}
					diagnostics = append(diagnostics, diagnostic.Diagnostic{
						Message: fmt.Sprintf("container %q does not set a seccomp profile of RuntimeDefault or Localhost", container.Name),
					})
				}
				return diagnostics
			}, nil
		},
	})
}

func seccompType(securityContext *v1.PodSecurityContext) v1.SeccompProfileType {
	if securityContext == nil || securityContext.SeccompProfile == nil {
		return ""
	}
	return securityContext.SeccompProfile.Type
}
