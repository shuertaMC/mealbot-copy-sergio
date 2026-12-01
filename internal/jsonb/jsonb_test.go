package jsonb

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValue(t *testing.T) {
	v, err := JSONB(`{"a":1}`).Value()
	require.NoError(t, err)
	assert.Equal(t, `{"a":1}`, v)

	for _, null := range []JSONB{nil, JSONB(""), JSONB("null")} {
		v, err = null.Value()
		require.NoError(t, err)
		assert.Nil(t, v)
	}
}

func TestScan(t *testing.T) {
	var j JSONB
	src := []byte(`{"a":1}`)
	require.NoError(t, j.Scan(src))
	src[2] = 'z' // driver buffers get reused; the scanned value must be a copy
	assert.Equal(t, JSONB(`{"a":1}`), j)

	require.NoError(t, j.Scan(`{"b":2}`))
	assert.Equal(t, JSONB(`{"b":2}`), j)

	require.NoError(t, j.Scan(nil))
	assert.Nil(t, j)
	assert.True(t, j.IsNull())

	assert.Error(t, j.Scan(42))
}

func TestJSONRoundTrip(t *testing.T) {
	type wrapper struct {
		Data JSONB `json:"data"`
	}
	out, err := json.Marshal(wrapper{Data: JSONB(`{"a":[1,2]}`)})
	require.NoError(t, err)
	assert.JSONEq(t, `{"data":{"a":[1,2]}}`, string(out))

	out, err = json.Marshal(wrapper{})
	require.NoError(t, err)
	assert.JSONEq(t, `{"data":null}`, string(out))

	var w wrapper
	require.NoError(t, json.Unmarshal([]byte(`{"data":{"x":true}}`), &w))
	assert.Equal(t, JSONB(`{"x":true}`), w.Data)
}

func TestEquals(t *testing.T) {
	assert.True(t, JSONB("{}").Equals(JSONB("{}")))
	assert.False(t, JSONB("{}").Equals(JSONB("[]")))
}
