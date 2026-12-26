package privilegeescalation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/lintcontext"
	"golang.stackrox.io/kube-linter/pkg/templates"
	v1 "k8s.io/api/core/v1"
)

func TestRequireExplicitFalse(t *testing.T) {
	template, ok := templates.Get("privilege-escalation-container")
	require.True(t, ok)
	yes, no := true, false
	pod := &v1.Pod{Spec: v1.PodSpec{
		Containers: []v1.Container{
			{Name: "no-context"},
			{Name: "omitted", SecurityContext: &v1.SecurityContext{}},
			{Name: "false", SecurityContext: &v1.SecurityContext{AllowPrivilegeEscalation: &no}},
			{Name: "true", SecurityContext: &v1.SecurityContext{AllowPrivilegeEscalation: &yes}},
			{Name: "privileged", SecurityContext: &v1.SecurityContext{AllowPrivilegeEscalation: &no, Privileged: &yes}},
			{Name: "sys-admin", SecurityContext: &v1.SecurityContext{AllowPrivilegeEscalation: &no, Capabilities: &v1.Capabilities{Add: []v1.Capability{"SYS_ADMIN"}}}},
			{Name: "other-capability", SecurityContext: &v1.SecurityContext{AllowPrivilegeEscalation: &no, Capabilities: &v1.Capabilities{Add: []v1.Capability{"NET_BIND_SERVICE"}}}},
		},
		InitContainers: []v1.Container{{Name: "init"}},
	}}
	legacy := []diagnostic.Diagnostic{
		{Message: "container \"true\" has AllowPrivilegeEscalation set to true."},
		{Message: "container \"privileged\" is Privileged hence allows privilege escalation."},
		{Message: "container \"sys-admin\" has SYS_ADMIN capability hence allows privilege escalation."},
	}
	strict := append(append([]diagnostic.Diagnostic{}, legacy...),
		diagnostic.Diagnostic{Message: "container \"no-context\" does not explicitly set allowPrivilegeEscalation to false"},
		diagnostic.Diagnostic{Message: "container \"omitted\" does not explicitly set allowPrivilegeEscalation to false"},
		diagnostic.Diagnostic{Message: "container \"init\" does not explicitly set allowPrivilegeEscalation to false"},
	)
	for _, tc := range []struct {
		name   string
		params map[string]interface{}
		want   []diagnostic.Diagnostic
	}{
		{name: "default", want: legacy},
		{name: "explicit opt-out", params: map[string]interface{}{"requireExplicitFalse": false}, want: legacy},
		{name: "strict opt-in", params: map[string]interface{}{"requireExplicitFalse": true}, want: strict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := template.ParseAndValidateParams(tc.params)
			require.NoError(t, err)
			check, err := template.Instantiate(parsed)
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, check(nil, lintcontext.Object{K8sObject: pod}))
		})
	}
}
