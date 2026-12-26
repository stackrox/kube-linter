package seccompprofile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/lintcontext"
	"golang.stackrox.io/kube-linter/pkg/templates"
	"golang.stackrox.io/kube-linter/pkg/templates/seccompprofile/internal/params"
	v1 "k8s.io/api/core/v1"
)

func TestContainerSeccompProfiles(t *testing.T) {
	template, ok := templates.Get(templateKey)
	require.True(t, ok)
	check, err := template.Instantiate(params.Params{})
	require.NoError(t, err)

	profile := func(kind v1.SeccompProfileType) *v1.SeccompProfile {
		return &v1.SeccompProfile{Type: kind}
	}
	pod := &v1.Pod{Spec: v1.PodSpec{
		SecurityContext: &v1.PodSecurityContext{
			SeccompProfile: profile(v1.SeccompProfileTypeRuntimeDefault),
		},
		Containers: []v1.Container{
			{Name: "inherit"},
			{Name: "inherit-with-security-context", SecurityContext: &v1.SecurityContext{}},
			{
				Name: "allowed-override",
				SecurityContext: &v1.SecurityContext{
					SeccompProfile: profile(v1.SeccompProfileTypeLocalhost),
				},
			},
			{
				Name: "unconfined",
				SecurityContext: &v1.SecurityContext{
					SeccompProfile: profile(v1.SeccompProfileTypeUnconfined),
				},
			},
		},
		InitContainers: []v1.Container{{
			Name: "unconfined-init",
			SecurityContext: &v1.SecurityContext{
				SeccompProfile: profile(v1.SeccompProfileTypeUnconfined),
			},
		}},
		EphemeralContainers: []v1.EphemeralContainer{{
			EphemeralContainerCommon: v1.EphemeralContainerCommon{
				Name: "unconfined-ephemeral",
				SecurityContext: &v1.SecurityContext{
					SeccompProfile: profile(v1.SeccompProfileTypeUnconfined),
				},
			},
		}},
	}}
	assert.ElementsMatch(t, []diagnostic.Diagnostic{
		{Message: "container \"unconfined\" does not set a seccomp profile of RuntimeDefault or Localhost"},
		{Message: "container \"unconfined-init\" does not set a seccomp profile of RuntimeDefault or Localhost"},
		{Message: "container \"unconfined-ephemeral\" does not set a seccomp profile of RuntimeDefault or Localhost"},
	}, check(nil, lintcontext.Object{K8sObject: pod}))
}
