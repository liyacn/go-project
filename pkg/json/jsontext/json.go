//go:build !go_json

package jsontext

import "encoding/json/jsontext"

var WithIndent = jsontext.WithIndent

type Value = jsontext.Value
