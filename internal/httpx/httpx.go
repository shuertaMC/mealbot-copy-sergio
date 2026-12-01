// Package httpx provides helpers for writing JSON response bodies.
// Reimplemented to replace the former github.com/johnamadeo/server helpers (its license was not verified, so no code was copied from it).
package httpx

import "encoding/json"

// Message : JSON body used for plain status and error responses
type Message struct {
	Message string
}

// StrToBytes : Encode a message string as a JSON response body
func StrToBytes(message string) []byte {
	bytes, _ := json.Marshal(Message{Message: message})
	return bytes
}

// ErrToBytes : Encode an error's text as a JSON response body
func ErrToBytes(err error) []byte {
	return StrToBytes(err.Error())
}
