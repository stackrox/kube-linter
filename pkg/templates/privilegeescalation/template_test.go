package privilegeescalation

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/lintcontext/mocks"
	"golang.stackrox.io/kube-linter/pkg/templates"
	"golang.stackrox.io/kube-linter/pkg/templates/privilegeescalation/internal/params"
	v1 "k8s.io/api/core/v1"
)

func TestPrivilegeEscalation(t *testing.T) {
	suite.Run(t, new(PrivilegeEscalationTestSuite))
}

type PrivilegeEscalationTestSuite struct {
	templates.TemplateTestSuite

	ctx *mocks.MockLintContext
}

func (s *PrivilegeEscalationTestSuite) SetupTest() {
	s.Init(templateKey)
	s.ctx = mocks.NewMockContext()
}

func (s *PrivilegeEscalationTestSuite) addDeploymentWithCapabilities(name string, add ...v1.Capability) {
	s.ctx.AddMockDeployment(s.T(), name)
	s.ctx.AddContainerToDeployment(s.T(), name, v1.Container{
		Name: "app",
		SecurityContext: &v1.SecurityContext{
			Capabilities: &v1.Capabilities{Add: add},
		},
	})
}

func (s *PrivilegeEscalationTestSuite) TestAddedCapabilities() {
	const (
		sysAdmin          = "sys-admin"
		sysAdminLowercase = "sys-admin-lowercase"
		all               = "all"
		allLowercase      = "all-lowercase"
		netBindService    = "net-bind-service"
		noCapabilities    = "no-capabilities"
	)

	s.addDeploymentWithCapabilities(sysAdmin, "SYS_ADMIN")
	s.addDeploymentWithCapabilities(sysAdminLowercase, "sys_admin")
	s.addDeploymentWithCapabilities(all, "ALL")
	s.addDeploymentWithCapabilities(allLowercase, "all")
	s.addDeploymentWithCapabilities(netBindService, "NET_BIND_SERVICE")
	s.addDeploymentWithCapabilities(noCapabilities)

	sysAdminMessage := []diagnostic.Diagnostic{
		{Message: "container \"app\" has SYS_ADMIN capability hence allows privilege escalation."},
	}
	allMessage := []diagnostic.Diagnostic{
		{Message: "container \"app\" adds ALL capabilities, including SYS_ADMIN, hence allows privilege escalation."},
	}

	s.Validate(s.ctx, []templates.TestCase{
		{
			Param: params.Params{},
			Diagnostics: map[string][]diagnostic.Diagnostic{
				sysAdmin:          sysAdminMessage,
				sysAdminLowercase: sysAdminMessage,
				all:               allMessage,
				allLowercase:      allMessage,
				netBindService:    nil,
				noCapabilities:    nil,
			},
			ExpectInstantiationError: false,
		},
	})
}
