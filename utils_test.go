package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetQueryParam(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		key     string
		want    string
		wantErr string
	}{
		{"present", "/members?org=ysc", "org", "ysc", ""},
		{"empty value", "/members?org=", "org", "", ""},
		{"missing", "/members", "org", "", "Request query parameters must contain org"},
		{"other key only", "/members?x=1", "org", "", "Request query parameters must contain org"},
		{"duplicated", "/members?org=a&org=b", "org", "", "Request query parameters must contain org"},
		{"escaped", "/members?org=a%20b", "org", "a b", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tc.url, nil)
			got, err := getQueryParam(r, tc.key)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("expected error %q, got %v", tc.wantErr, err)
				}
				if got != "" {
					t.Errorf("expected empty value on error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetQueryParams(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		keys    []string
		want    []string
		wantErr string
	}{
		{"all present, order follows keys", "/x?b=2&a=1", []string{"a", "b"}, []string{"1", "2"}, ""},
		{"no keys", "/x?a=1", []string{}, []string{}, ""},
		{"missing key", "/x?a=1", []string{"a", "b"}, []string{}, "Request query parameters does not contain b"},
		{"duplicated key", "/x?a=1&a=2", []string{"a"}, []string{}, "Request query parameters does not contain a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tc.url, nil)
			got, err := getQueryParams(r, tc.keys)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("expected error %q, got %v", tc.wantErr, err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}
