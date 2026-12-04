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

func TestJSONBMarshalUnmarshal(t *testing.T) {
	var nilJ JSONB
	if b, err := nilJ.MarshalJSON(); err != nil || string(b) != "null" {
		t.Errorf("nil MarshalJSON = %q, %v", b, err)
	}

	src := []byte(`{"a":1}`)
	var j JSONB
	if err := j.UnmarshalJSON(src); err != nil {
		t.Fatal(err)
	}
	src[2] = 'x'
	if string(j) != `{"a":1}` {
		t.Errorf("UnmarshalJSON did not copy: %q", j)
	}

	var p *JSONB
	if err := p.UnmarshalJSON(src); err == nil {
		t.Error("expected error on nil pointer")
	}
}
