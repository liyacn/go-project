package handler

import (
	"time"

	"project/pkg/logger"
	"project/pkg/storage"
	"project/pkg/wechat"
	"project/task/internal/service"
)

type Config struct {
	Cos storage.CosConfig
	// Oss    storage.OssConfig
	Cdn    string
	Wechat struct {
		Appid  string
		Secret string
	}
}

type Handler struct {
	service *service.Service
	storage storage.API
	wechat  wechat.BasicAPI
}

func New(cfg *Config, srv *service.Service) *Handler {
	return &Handler{
		service: srv,
		storage: storage.NewCOS(&cfg.Cos),
		// storage:         storage.NewOSS(&cfg.Oss),
		wechat: wechat.NewBasicAPI(cfg.Wechat.Appid, cfg.Wechat.Secret, logger.NewHttpClient(15*time.Second)),
	}
}
