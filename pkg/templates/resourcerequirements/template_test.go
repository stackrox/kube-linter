package resourcerequirements

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.stackrox.io/kube-linter/pkg/diagnostic"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func TestResourceRequirements(t *testing.T) {
	cases := []struct {
		name     string
		requests v1.ResourceList
		limits   v1.ResourceList
		expected []diagnostic.Diagnostic
	}{
		{
			name: "no requirements",
		},
		{
			name:     "requests only",
			requests: v1.ResourceList{v1.ResourceCPU: resource.MustParse("1")},
		},
		{
			name:   "limits only",
			limits: v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi")},
		},
		{
			name:     "different resource keys",
			requests: v1.ResourceList{v1.ResourceCPU: resource.MustParse("1")},
			limits:   v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi")},
		},
		{
			name: "equal quantities with different units",
			requests: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("1000m"),
				v1.ResourceMemory: resource.MustParse("1024Mi"),
			},
			limits: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("1"),
				v1.ResourceMemory: resource.MustParse("1Gi"),
			},
		},
		{
			name: "requests below limits",
			requests: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("250m"),
				v1.ResourceMemory: resource.MustParse("512Mi"),
			},
			limits: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("1"),
				v1.ResourceMemory: resource.MustParse("1Gi"),
			},
		},
		{
			name: "multiple requests exceed their limits",
			requests: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("2"),
				v1.ResourceMemory: resource.MustParse("1Gi"),
			},
			limits: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("500m"),
				v1.ResourceMemory: resource.MustParse("512Mi"),
			},
			expected: []diagnostic.Diagnostic{
				{Message: "container \"app\" has cpu request 2 greater than its limit 500m"},
				{Message: "container \"app\" has memory request 1Gi greater than its limit 512Mi"},
			},
		},
		{
			name:     "explicit zero limit",
			requests: v1.ResourceList{v1.ResourceCPU: resource.MustParse("100m")},
			limits:   v1.ResourceList{v1.ResourceCPU: resource.MustParse("0")},
			expected: []diagnostic.Diagnostic{
				{Message: "container \"app\" has cpu request 100m greater than its limit 0"},
			},
		},
		{
			name:     "ephemeral storage request exceeds limit",
			requests: v1.ResourceList{v1.ResourceEphemeralStorage: resource.MustParse("1Gi")},
			limits:   v1.ResourceList{v1.ResourceEphemeralStorage: resource.MustParse("512Mi")},
			expected: []diagnostic.Diagnostic{
				{Message: "container \"app\" has ephemeral-storage request 1Gi greater than its limit 512Mi"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			container := &v1.Container{
				Name: "app",
				Resources: v1.ResourceRequirements{
					Requests: tc.requests,
					Limits:   tc.limits,
				},
			}
			assert.Equal(t, tc.expected, checkResourceRequirements(container))
		})
	}
}
