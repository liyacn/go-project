package logger

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"sync/atomic"

	"project/pkg/json/jsontext"

	"project/pkg/json"
)

var handle = func(*columns) {}

func setLogToFile(topic string) {
	writer, err := NewFileWriter(&Rotate{
		FileName:     "log/" + topic + "/app.log",
		MaxMegabytes: 100,
		MaxBackups:   2,
	})
	if err != nil {
		log.Fatal(err)
	}
	handle = func(c *columns) {
		buf := bytes.NewBuffer(nil)
		_ = json.MarshalWrite(buf, c)
		buf.WriteByte(10)
		b := matchReplace(buf.Bytes())
		writer.Write(b)
	}
}

func setLogToStdout() {
	handle = func(c *columns) {
		buf := bytes.NewBuffer(nil)
		_ = json.MarshalWrite(buf, c)
		buf.WriteByte(10)
		b := matchReplace(buf.Bytes())
		os.Stdout.Write(b)
	}
}

func setLogToFormat() {
	var colorNum int32
	handle = func(c *columns) {
		buf := bytes.NewBuffer(nil)
		_ = json.MarshalWrite(buf, c, jsontext.WithIndent("\t"))
		buf.WriteByte(10)
		b := matchReplace(buf.Bytes())
		colorNum = atomic.AddInt32(&colorNum, 3) & 7 // 相邻日志使用不同颜色(黄青红蓝灰绿紫黑)
		fmt.Printf("\x1b[0;%dm%s\x1b[0m", colorNum+30, b)
	}
}
