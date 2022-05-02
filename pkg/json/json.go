//go:build !go_json

package json

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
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
