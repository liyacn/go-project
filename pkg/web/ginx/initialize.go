package ginx

import (
	"io"

	"project/pkg/json"
	"project/pkg/process"

	"github.com/gin-gonic/gin"
	ginjson "github.com/gin-gonic/gin/codec/json"
)

type jsonCodec struct{}

func (jsonCodec) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func (jsonCodec) Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func (jsonCodec) MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return json.MarshalIndent(v, prefix, indent)
}

func (jsonCodec) NewEncoder(writer io.Writer) ginjson.Encoder {
	return json.NewEncoder(writer)
}

func (jsonCodec) NewDecoder(reader io.Reader) ginjson.Decoder {
	return json.NewDecoder(reader)
}

func Initialize() {
	if process.GetEnv() != process.EnvDev {
		gin.SetMode(gin.ReleaseMode)
	}
	ginjson.API = jsonCodec{}
}
