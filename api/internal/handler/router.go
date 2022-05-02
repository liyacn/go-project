package handler

import (
	"project/pkg/web/ginx"

	"github.com/gin-gonic/gin"
)

func register(r *gin.Engine, h *Handler) {
	r.GET("/", func(c *gin.Context) { c.String(OK, "OK") })
	r.Use(ginx.SetContext, ginx.Recover)

	api := r.Group("", ginx.AccessLog)

	api.POST("wechat/login", h.WechatLogin)

	{
		g := api.Group("wechat", h.CheckAuth)
		g.POST("phone", h.WechatPhone)
		g.POST("user/profile", h.UserProfile)
		g.POST("user/info", h.UserInfo)
	}
}
