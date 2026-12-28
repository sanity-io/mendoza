package mendoza_test

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"testing"

	"github.com/sanity-io/mendoza"
	"github.com/stretchr/testify/require"
)

func TestRepeatedElements(t *testing.T) {
	for _, tc := range []struct {
		name  string
		left  string
		right string
		patch string
	}{
		{
			name:  "append",
			left:  `["a","a","a"]`,
			right: `["a","a","a","a"]`,
			patch: `[2,21,0,3,21,0,1]`,
		},
		{
			name:  "move",
			left:  `["a","a","b","a"]`,
			right: `["a","b","a","a"]`,
			patch: `[2,21,0,1,21,2,4,21,0,1]`,
		},
		{
			name:  "insert",
			left:  `["b","a","a"]`,
			right: `["a","a","c","a"]`,
			patch: `[2,21,1,3,20,"c",21,1,2]`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var left, right interface{}
			require.NoError(t, json.Unmarshal([]byte(tc.left), &left))
			require.NoError(t, json.Unmarshal([]byte(tc.right), &right))

			patch, err := mendoza.CreatePatch(left, right)
			require.NoError(t, err)
			data, err := json.Marshal(patch)
			require.NoError(t, err)
			require.Equal(t, tc.patch, string(data))
		})
	}
}

func TestRepeatedElementsRoundtrip(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))

	randomSlice := func() interface{} {
		result := make([]interface{}, rnd.Intn(12))
		for i := range result {
			result[i] = string(rune('a' + rnd.Intn(3)))
		}
		return result
	}

	for i := 0; i < 5000; i++ {
		left, right := randomSlice(), randomSlice()

		patch1, patch2, err := mendoza.CreateDoublePatch(left, right)
		require.NoError(t, err)
		require.Equal(t, right, mendoza.ApplyPatch(left, patch1))
		require.Equal(t, left, mendoza.ApplyPatch(right, patch2))
	}
}

func BenchmarkCreateDoublePatchSliceAppend(b *testing.B) {
	for _, bc := range []struct {
		name    string
		element func(i int) interface{}
	}{
		{"repeated", func(i int) interface{} { return "value" }},
		{"unique", func(i int) interface{} { return fmt.Sprintf("value%d", i) }},
		{"objects", func(i int) interface{} {
			return map[string]interface{}{"_type": "item", "key": fmt.Sprint(i)}
		}},
	} {
		b.Run(bc.name, func(b *testing.B) {
			right := make([]interface{}, 28001)
			for i := range right {
				right[i] = bc.element(i)
			}
			left := right[:len(right)-1]

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, _, err := mendoza.CreateDoublePatch(left, right); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
