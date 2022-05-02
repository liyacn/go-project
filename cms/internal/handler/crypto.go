package handler

import (
	"project/cms/internal/proto"
	"project/pkg/web/errcode"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CryptoEncrypt(c *gin.Context) {
	var r proto.CryptoArgs
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(errcode.ParamsInvalid.Response())
		return
	}
	c.JSON(OK, &proto.CryptoResp{Result: h.aes.Encrypt([]byte(r.Text))})
}

func (h *Handler) CryptoDecrypt(c *gin.Context) {
	var r proto.CryptoArgs
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(errcode.ParamsInvalid.Response())
		return
	}
	c.JSON(OK, &proto.CryptoResp{Result: string(h.aes.Decrypt(r.Text))})
}
