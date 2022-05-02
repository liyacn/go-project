//go:build go_json

package json

import (
	json "github.com/goccy/go-json"
	jsonv2 "github.com/goccy/go-json/v2"
)

var (
	Marshal       = jsonv2.Marshal
	Unmarshal     = jsonv2.Unmarshal
	MarshalWrite  = jsonv2.MarshalWrite
	UnmarshalRead = jsonv2.UnmarshalRead
)

var (
	MarshalIndent = json.MarshalIndent
	NewEncoder    = json.NewEncoder
	NewDecoder    = json.NewDecoder
	Valid         = json.Valid
)

type RawMessage = json.RawMessage
