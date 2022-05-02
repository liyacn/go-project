package handler

import (
	"sort"
	"strings"

	"project/cms/internal/proto"
	"project/model/entity"
	"project/pkg/logger"
	"project/pkg/types"
	"project/pkg/web/errcode"

	"github.com/gin-gonic/gin"
)

func (h *Handler) SystemActionSync(g *gin.Engine) gin.HandlerFunc {
	return func(c *gin.Context) {
		aks, err := h.service.SystemActionKeyNames(c, false)
		if err != nil {
			logger.FromContext(c).Error("service.SystemActionKeyNames error", err)
			c.JSON(errcode.CommonServerError.Response())
			return
		}
		oldActionSet := make(map[string]struct{})
		oldGroupSet := make(map[string]struct{})
		for _, v := range aks {
			if strings.HasPrefix(v, "/") {
				oldActionSet[v] = struct{}{}
			} else {
				oldGroupSet[v] = struct{}{}
			}
		}
		newGroupSet := make(map[string]struct{})
		var newGroupKeys []string
		routes := g.Routes()
		actionCreate := make([]*entity.SystemAction, 0, len(routes))
		sortNum := 1
		for _, v := range routes {
			paths := strings.Split(v.Path[1:], "/")
			if len(paths) < 2 {
				continue
			}
			if _, ok := newGroupSet[paths[0]]; !ok {
				newGroupSet[paths[0]] = struct{}{}
				newGroupKeys = append(newGroupKeys, paths[0])
			}
			if _, ok := oldActionSet[v.Path]; ok { // 存在则跳过
				delete(oldActionSet, v.Path)
			} else { // 不存在则插入
				actionCreate = append(actionCreate, &entity.SystemAction{
					KeyName: v.Path,
					Sort:    sortNum,
				})
			}
			sortNum++
		}
		sortNum = 1
		for _, key := range newGroupKeys {
			if _, ok := oldGroupSet[key]; ok { // 存在则跳过
				delete(oldGroupSet, key)
			} else { // 不存在则插入
				actionCreate = append(actionCreate, &entity.SystemAction{
					KeyName: key,
					Sort:    sortNum,
				})
			}
			sortNum++
		}
		actionDelete := append(types.Keys(oldActionSet), types.Keys(oldGroupSet)...) // 多余的删除
		err = h.service.SystemActionSave(c, &proto.SystemActionSyncData{
			Delete: actionDelete,
			Create: actionCreate,
		})
		if err != nil {
			logger.FromContext(c).Error("service.SystemActionSave error", err)
			c.JSON(errcode.CommonServerError.Response())
			return
		}
		h.SystemActionList(c)
	}
}

func (h *Handler) SystemActionList(c *gin.Context) {
	data, err := h.service.SystemActionList(c)
	if err != nil {
		logger.FromContext(c).Error("service.SystemActionList error", err)
		c.JSON(errcode.CommonServerError.Response())
		return
	}
	sort.Slice(data, func(i, j int) bool {
		return data[i].Sort < data[j].Sort
	})
	var list []*proto.SystemActionGroup
	routes := make(map[string][]*entity.SystemAction)
	for _, v := range data {
		if strings.HasPrefix(v.KeyName, "/") {
			group := v.KeyName[1 : strings.Index(v.KeyName[1:], "/")+1]
			routes[group] = append(routes[group], v)
		} else {
			list = append(list, &proto.SystemActionGroup{SystemAction: v})
		}
	}
	for _, v := range list {
		v.Sub = routes[v.KeyName]
	}
	c.JSON(OK, &proto.SystemActionMenuListResp{List: list})
}

func (h *Handler) SystemActionUpdate(c *gin.Context) {
	var r proto.SystemActionUpdateArgs
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(errcode.ParamsInvalid.Response())
		return
	}
	err := h.service.SystemActionUpdate(c, &entity.SystemAction{
		KeyName: r.KeyName,
		Title:   r.Title,
		Sort:    r.Sort,
	})
	if err != nil {
		logger.FromContext(c).Error("service.SystemActionUpdate error", &r, err)
		c.JSON(errcode.CommonServerError.Response())
		return
	}
	c.JSON(OK, nil)
}
