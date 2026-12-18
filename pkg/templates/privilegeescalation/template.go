package privilegeescalation

import (
	"fmt"
	"strings"

	"golang.stackrox.io/kube-linter/pkg/check"
	"golang.stackrox.io/kube-linter/pkg/config"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/objectkinds"
	"golang.stackrox.io/kube-linter/pkg/templates"
	"golang.stackrox.io/kube-linter/pkg/templates/privilegeescalation/internal/params"
	"golang.stackrox.io/kube-linter/pkg/templates/util"
	v1 "k8s.io/api/core/v1"
)

const (
	templateKey        = "privilege-escalation-container"
	sysAdminCapability = "SYS_ADMIN"
	allCapabilities    = "ALL"
)

func init() {
	templates.Register(check.Template{
		HumanName:   "Privilege Escalation on Containers",
		Key:         templateKey,
		Description: "Flag containers of allowing privilege escalation",
		SupportedObjectKinds: config.ObjectKindsDesc{
			ObjectKinds: []string{objectkinds.DeploymentLike},
		},
		Parameters:             params.ParamDescs,
		ParseAndValidateParams: params.ParseAndValidate,
		Instantiate: params.WrapInstantiateFunc(func(_ params.Params) (check.Func, error) {
			return util.PerContainerCheck(func(container *v1.Container) []diagnostic.Diagnostic {
				securityContext := container.SecurityContext
				if securityContext == nil {
					return nil
				}
				if securityContext.AllowPrivilegeEscalation != nil && *securityContext.AllowPrivilegeEscalation {
					return []diagnostic.Diagnostic{{Message: fmt.Sprintf("container %q has AllowPrivilegeEscalation set to true.", container.Name)}}
				}
				if securityContext.Privileged != nil && *securityContext.Privileged {
					return []diagnostic.Diagnostic{{Message: fmt.Sprintf("container %q is Privileged hence allows privilege escalation.", container.Name)}}
				}
				if securityContext.Capabilities != nil {
					// Container runtimes match capability names case-insensitively,
					// and "ALL" adds every capability, SYS_ADMIN included.
					for _, capability := range securityContext.Capabilities.Add {
						if strings.EqualFold(string(capability), sysAdminCapability) {
							return []diagnostic.Diagnostic{{Message: fmt.Sprintf("container %q has SYS_ADMIN capability hence allows privilege escalation.", container.Name)}}
						}
						if strings.EqualFold(string(capability), allCapabilities) {
							return []diagnostic.Diagnostic{{Message: fmt.Sprintf("container %q adds ALL capabilities, including SYS_ADMIN, hence allows privilege escalation.", container.Name)}}
						}
					}
				}
				return nil
			}), nil
		}),
	})
}
