package resourcerequirements

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	"golang.stackrox.io/kube-linter/pkg/lintcontext"
	"golang.stackrox.io/kube-linter/pkg/templates"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func TestResourceRequirementsConfiguredTemplate(t *testing.T) {
	template, ok := templates.Get(templateKey)
	require.True(t, ok)
	_, err := template.ParseAndValidateParams(map[string]interface{}{"unexpected": true})
	require.Error(t, err)
	parsed, err := template.ParseAndValidateParams(nil)
	require.NoError(t, err)
	check, err := template.Instantiate(parsed)
	require.NoError(t, err)

	invalid := v1.ResourceRequirements{
		Requests: v1.ResourceList{v1.ResourceCPU: resource.MustParse("1")},
		Limits:   v1.ResourceList{v1.ResourceCPU: resource.MustParse("500m")},
	}
	pod := &v1.Pod{Spec: v1.PodSpec{
		Containers:     []v1.Container{{Name: "app", Resources: invalid}, {Name: "no-limits"}},
		InitContainers: []v1.Container{{Name: "init", Resources: invalid}},
		EphemeralContainers: []v1.EphemeralContainer{{
			EphemeralContainerCommon: v1.EphemeralContainerCommon{Name: "ephemeral", Resources: invalid},
		}},
	}}
	assert.ElementsMatch(t, []diagnostic.Diagnostic{
		{Message: "container \"app\" has cpu request 1 greater than its limit 500m"},
		{Message: "container \"init\" has cpu request 1 greater than its limit 500m"},
		{Message: "container \"ephemeral\" has cpu request 1 greater than its limit 500m"},
	}, check(nil, lintcontext.Object{K8sObject: pod}))
	assert.Empty(t, check(nil, lintcontext.Object{K8sObject: &v1.ConfigMap{}}))
}
