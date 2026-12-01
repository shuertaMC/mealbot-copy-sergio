package httpx

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStrToBytes(t *testing.T) {
	assert.Equal(t, `{"Message":"hello"}`, string(StrToBytes("hello")))
}

func TestErrToBytes(t *testing.T) {
	assert.Equal(t, `{"Message":"bad \"thing\""}`, string(ErrToBytes(errors.New(`bad "thing"`))))
}
