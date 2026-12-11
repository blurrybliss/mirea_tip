package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
	cases := []struct {
		a, b, want int
	}{
		{2, 3, 5},
		{10, -5, 5},
		{0, 0, 0},
		{-1, -1, -2},
		{100, 200, 300},
	}

	for _, c := range cases {
		got := Sum(c.a, c.b)
		assert.Equal(t, c.want, got, "Sum(%d, %d)", c.a, c.b)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	require.NoError(t, err)
	assert.Equal(t, 5, got)

	_, err = Divide(10, 0)
	assert.Error(t, err)
	assert.Equal(t, "divide by zero", err.Error())
}

func BenchmarkSum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Sum(123, 456)
	}
}