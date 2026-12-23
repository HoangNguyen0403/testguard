// Excerpt from mlx/array_test.go, https://github.com/ollama/ollama, commit 587e5b47c83ac2a273595f3040d0cac7b8e4f475. Copyright (c) Ollama. MIT.
// Kept because the checks run on a custom test handle that TestGuard does not recognise.
package mlx

import (
	"testing"

	"github.com/ollama/ollama/mlx/mlxthread/mlxthreadtest"
)

func TestFromValue(t *testing.T) {
	withMLXThread(t, func(t *mlxthreadtest.T) {
		for got, want := range map[*Array]DType{
			FromValue(true):              DTypeBool,
			FromValue(false):             DTypeBool,
			FromValue(int(7)):            DTypeInt32,
			FromValue(float32(3.14)):     DTypeFloat32,
			FromValue(float64(2.71)):     DTypeFloat64,
			FromValue(complex64(1 + 2i)): DTypeComplex64,
		} {
			if got.DType() != want {
				t.Errorf("%s: want %v, got %v", want, want, got)
			}
		}
	})
}
