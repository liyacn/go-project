package handler

import (
	"bytes"
	"io"

	"project/cms/internal/proto"
	"project/pkg/files"
	"project/pkg/logger"
	"project/pkg/web/errcode"

	"github.com/gin-gonic/gin"
)

func (h *Handler) UploadImage(c *gin.Context) {
	h.upload(c, 500*files.KB, "image", "jpg/png/gif", files.CheckImage)
}

func (h *Handler) UploadAudio(c *gin.Context) {
	h.upload(c, 2*files.MB, "audio", "mp3/wav/oga", files.CheckAudio)
}

func (h *Handler) UploadVideo(c *gin.Context) {
	h.upload(c, 5*files.MB, "video", "mp4/webm/ogv", files.CheckVideo)
}

func (h *Handler) UploadPDF(c *gin.Context) {
	h.upload(c, 1*files.MB, "doc", "pdf", files.CheckPDF)
}

func (h *Handler) upload(c *gin.Context, maxSize int64, fileType, exts string, check func([]byte) string) {
	f, err := c.FormFile("file")
	if err != nil {
		c.JSON(errcode.ParamsInvalid.Response())
		return
	}
	if f.Size > maxSize {
		c.JSON(errcode.EntityTooLarge.WithMsg("单个文件限制" + files.FormatByte(maxSize) + "内"))
		return
	}
	file, err := f.Open()
	if err != nil {
		c.JSON(errcode.CommonServerError.Response())
		return
	}
	defer file.Close()
	b, err := io.ReadAll(file)
	if err != nil {
		c.JSON(errcode.CommonServerError.Response())
		return
	}
	ext := check(b)
	if ext == "" {
		c.JSON(errcode.UnsupportedMediaType.WithMsg("无效的" + fileType + "类型，仅支持" + exts + "格式"))
		return
	}
	remotePath := "/" + fileType + "/" + files.GenFileName(b) + "." + ext
	err = h.storage.PutObject(c, remotePath, bytes.NewReader(b))
	if err != nil {
		logger.FromContext(c).Error("storage.PutObject error", err)
		c.JSON(errcode.BadGateway.Response())
		return
	}
	c.JSON(OK, &proto.UploadResp{
		Host: h.cdn,
		Path: remotePath,
	})
}
