package handler

import (
	"project/cms/internal/proto"
	"project/pkg/web/errcode"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CryptoEncrypt(c *gin.Context) {
	var r proto.CryptoArgs
	_ = c.ShouldBindJSON(&r)
	if l := len([]rune(r.Text)); l < 2 || l > 100 {
		c.JSON(errcode.ParamsInvalid.WithMsg("请输入2~100字符明文"))
		return
	}
	c.JSON(OK, &proto.CryptoResp{Result: h.aes.Encrypt([]byte(r.Text))})
}

func (h *Handler) CryptoDecrypt(c *gin.Context) {
	var r proto.CryptoArgs
	_ = c.ShouldBindJSON(&r)
	if l := len(r.Text); l < 4 || l > 400 {
		c.JSON(errcode.ParamsInvalid.WithMsg("请输入4~400字符密文"))
		return
	}
	c.JSON(OK, &proto.CryptoResp{Result: string(h.aes.Decrypt(r.Text))})
}
