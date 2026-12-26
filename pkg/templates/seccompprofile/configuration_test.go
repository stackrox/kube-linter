package seccompprofile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/lintcontext"
	"golang.stackrox.io/kube-linter/pkg/templates"
	v1 "k8s.io/api/core/v1"
)

func TestSeccompConfigurationAndMissingPodProfile(t *testing.T) {
	template, ok := templates.Get(templateKey)
	require.True(t, ok)
	_, err := template.ParseAndValidateParams(map[string]interface{}{"unexpected": true})
	require.Error(t, err)
	parsed, err := template.ParseAndValidateParams(nil)
	require.NoError(t, err)
	check, err := template.Instantiate(parsed)
	require.NoError(t, err)

	for _, tc := range []struct {
		name       string
		podContext *v1.PodSecurityContext
	}{
		{name: "missing pod security context"},
		{name: "missing pod seccomp profile", podContext: &v1.PodSecurityContext{}},
		{name: "unconfined pod profile", podContext: &v1.PodSecurityContext{SeccompProfile: &v1.SeccompProfile{Type: v1.SeccompProfileTypeUnconfined}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pod := &v1.Pod{Spec: v1.PodSpec{
				SecurityContext: tc.podContext,
				Containers: []v1.Container{
					{Name: "inherit"},
					{Name: "override", SecurityContext: &v1.SecurityContext{SeccompProfile: &v1.SeccompProfile{Type: v1.SeccompProfileTypeRuntimeDefault}}},
				},
			}}
			assert.Equal(t, []diagnostic.Diagnostic{{Message: "container \"inherit\" does not set a seccomp profile of RuntimeDefault or Localhost"}}, check(nil, lintcontext.Object{K8sObject: pod}))
		})
	}
	assert.Empty(t, check(nil, lintcontext.Object{K8sObject: &v1.ConfigMap{}}))
}
