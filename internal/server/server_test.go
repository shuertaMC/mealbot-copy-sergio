package server

import (
	"errors"
	"testing"
)

func TestResponseEncoding(t *testing.T) {
	if got := string(StrToBytes("hi")); got != `{"Message":"hi"}` {
		t.Errorf("StrToBytes = %s", got)
	}
	if got := string(ErrToBytes(errors.New("bad"))); got != `{"Message":"bad"}` {
		t.Errorf("ErrToBytes = %s", got)
	}
}

func TestJSONBRoundTrip(t *testing.T) {
	var j JSONB
	if err := j.Scan([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	v, _ := j.Value()
	if v != `{"a":1}` {
		t.Errorf("Value = %v", v)
	}
	if !JSONB(nil).IsNull() || !JSONB("null").IsNull() || j.IsNull() {
		t.Error("IsNull misbehaves")
	}
	if err := j.Scan(nil); err != nil || j != nil {
		t.Error("Scan(nil) should clear")
	}
	if err := j.Scan("str"); err == nil {
		t.Error("Scan of non-bytes should fail")
	}
}
