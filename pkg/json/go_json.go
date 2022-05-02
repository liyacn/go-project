//go:build go_json

package json

import (
	v1 "github.com/goccy/go-json"
	v2 "github.com/goccy/go-json/v2"
)

type (
	RawMessage = v1.RawMessage
	Number     = v1.Number
)

var (
	MarshalIndent = v1.MarshalIndent
	NewEncoder    = v1.NewEncoder
	NewDecoder    = v1.NewDecoder
	Valid         = v1.Valid
)

var (
	Marshal       = v2.Marshal
	Unmarshal     = v2.Unmarshal
	MarshalWrite  = v2.MarshalWrite
	UnmarshalRead = v2.UnmarshalRead
)
