package params

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.stackrox.io/kube-linter/pkg/check"
)

func TestParameterContract(t *testing.T) {
	parsed, err := ParseAndValidate(map[string]interface{}{})
	require.NoError(t, err)
	require.IsType(t, Params{}, parsed)

	called := false
	instantiate := WrapInstantiateFunc(func(p Params) (check.Func, error) {
		assert.Equal(t, Params{}, p)
		called = true
		return nil, nil
	})
	_, err = instantiate(parsed)
	require.NoError(t, err)
	assert.True(t, called)

	_, err = ParseAndValidate(map[string]interface{}{"unknownParameter": true})
	assert.Error(t, err)
}
