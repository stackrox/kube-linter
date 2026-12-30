package seccompprofile

import (
	"fmt"

	v1 "k8s.io/api/core/v1"

	"golang.stackrox.io/kube-linter/pkg/check"
	"golang.stackrox.io/kube-linter/pkg/config"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/extract"
	"golang.stackrox.io/kube-linter/pkg/lintcontext"
	"golang.stackrox.io/kube-linter/pkg/objectkinds"
	"golang.stackrox.io/kube-linter/pkg/templates"
	"golang.stackrox.io/kube-linter/pkg/templates/seccompprofile/internal/params"
)

const templateKey = "seccomp-profile"

func init() {
	templates.Register(check.Template{
		Key:                    templateKey,
		HumanName:              "Seccomp Profile",
		Description:            "Flag pods and containers that do not set a seccomp profile of RuntimeDefault or Localhost",
		SupportedObjectKinds:   config.ObjectKindsDesc{ObjectKinds: []string{objectkinds.DeploymentLike}},
		Parameters:             params.ParamDescs,
		ParseAndValidateParams: params.ParseAndValidate,
		Instantiate: params.WrapInstantiateFunc(func(_ params.Params) (check.Func, error) {
			return func(_ lintcontext.LintContext, object lintcontext.Object) []diagnostic.Diagnostic {
				podSpec, found := extract.PodSpec(object.K8sObject)
				if !found {
					return nil
				}
				podProfile := seccompType(podSpec.SecurityContext)
				var diagnostics []diagnostic.Diagnostic
				for _, container := range podSpec.AllContainers() {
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
		}),
	})
}

func seccompType(securityContext *v1.PodSecurityContext) v1.SeccompProfileType {
	if securityContext == nil || securityContext.SeccompProfile == nil {
		return ""
	}
	return securityContext.SeccompProfile.Type
}
