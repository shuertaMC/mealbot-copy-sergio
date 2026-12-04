package server

import "encoding/json"

// Message is the JSON body of simple responses.
type Message struct {
	Message string
}

// StrToBytes encodes message as a JSON Message.
func StrToBytes(message string) []byte {
	bytes, _ := json.Marshal(Message{message})
	return bytes
}

// ErrToBytes encodes err as a JSON Message.
func ErrToBytes(err error) []byte {
	bytes, _ := json.Marshal(Message{err.Error()})
	return bytes
}
