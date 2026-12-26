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
	s.Init("privilege-escalation-container")
	s.ctx = mocks.NewMockContext()
}

func (s *PrivilegeEscalationTestSuite) TestRequireExplicitFalseFlagsMissingField() {
	const deploymentName = "missing-field"

	s.ctx.AddMockDeployment(s.T(), deploymentName)
	s.ctx.AddContainerToDeployment(s.T(), deploymentName, v1.Container{
		Name: "app",
		SecurityContext: &v1.SecurityContext{
			RunAsNonRoot: boolPtr(true),
		},
	})

	s.Validate(s.ctx, []templates.TestCase{
		{
			Param:       params.Params{RequireExplicitFalse: true},
			Diagnostics: map[string][]diagnostic.Diagnostic{
				deploymentName: {
					{Message: `container "app" does not explicitly set allowPrivilegeEscalation to false`},
				},
			},
		},
		{
			Param:       params.Params{},
			Diagnostics: nil,
		},
	})
}

func (s *PrivilegeEscalationTestSuite) TestRequireExplicitFalseFlagsMissingSecurityContext() {
	const deploymentName = "no-security-context"

	s.ctx.AddMockDeployment(s.T(), deploymentName)
	s.ctx.AddContainerToDeployment(s.T(), deploymentName, v1.Container{
		Name: "app",
	})

	s.Validate(s.ctx, []templates.TestCase{
		{
			Param:       params.Params{RequireExplicitFalse: true},
			Diagnostics: map[string][]diagnostic.Diagnostic{
				deploymentName: {
					{Message: `container "app" does not explicitly set allowPrivilegeEscalation to false`},
				},
			},
		},
		{
			Param:       params.Params{},
			Diagnostics: nil,
		},
	})
}

func (s *PrivilegeEscalationTestSuite) TestExplicitFalsePasses() {
	const deploymentName = "explicit-false"

	s.ctx.AddMockDeployment(s.T(), deploymentName)
	s.ctx.AddContainerToDeployment(s.T(), deploymentName, v1.Container{
		Name: "app",
		SecurityContext: &v1.SecurityContext{
			AllowPrivilegeEscalation: boolPtr(false),
		},
	})

	s.Validate(s.ctx, []templates.TestCase{
		{
			Param:       params.Params{RequireExplicitFalse: true},
			Diagnostics: nil,
		},
	})
}

func (s *PrivilegeEscalationTestSuite) TestExplicitTrueStillFlagged() {
	const deploymentName = "explicit-true"

	s.ctx.AddMockDeployment(s.T(), deploymentName)
	s.ctx.AddContainerToDeployment(s.T(), deploymentName, v1.Container{
		Name: "app",
		SecurityContext: &v1.SecurityContext{
			AllowPrivilegeEscalation: boolPtr(true),
		},
	})

	s.Validate(s.ctx, []templates.TestCase{
		{
			Param:       params.Params{RequireExplicitFalse: true},
			Diagnostics: map[string][]diagnostic.Diagnostic{
				deploymentName: {
					{Message: `container "app" has AllowPrivilegeEscalation set to true.`},
				},
			},
		},
	})
}

func boolPtr(v bool) *bool {
	return &v
}
