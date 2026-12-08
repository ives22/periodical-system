package api

import (
	"periodical/internal/apps/memo"
	"periodical/internal/apps/token"
	"periodical/internal/middleware"
	"periodical/internal/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MemoApiHandler struct {
	svc memo.Service
}

func NewMemoApiHandler(svc memo.Service) *MemoApiHandler {
	return &MemoApiHandler{
		svc: svc,
	}
}

func (h *MemoApiHandler) Registry(r gin.IRouter, tokenSvc token.Service) {
	v1 := r.Group("v1/memo")
	v1.Use(middleware.Auth(tokenSvc))

	v1.GET("/list", h.QueryMemos)
	v1.POST("", h.CreateMemo)
	v1.PUT("/:id", h.UpdateMemo)
	v1.DELETE("/:id", h.DeleteMemo)
}

func (h *MemoApiHandler) QueryMemos(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	if tk == nil {
		response.Failed(c, response.CodeUnauthorized)
		return
	}

	items, err := h.svc.QueryMemos(c.Request.Context(), &memo.QueryMemoRequest{
		UserID:  tk.UserId,
		Keyword: c.Query("keyword"),
	})
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, items)
}

func (h *MemoApiHandler) CreateMemo(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	if tk == nil {
		response.Failed(c, response.CodeUnauthorized)
		return
	}

	req := &memo.CreateMemoRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.UserID = tk.UserId

	ins, err := h.svc.CreateMemo(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *MemoApiHandler) UpdateMemo(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	if tk == nil {
		response.Failed(c, response.CodeUnauthorized)
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	req := &memo.UpdateMemoRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ID = id
	req.UserID = tk.UserId

	ins, err := h.svc.UpdateMemo(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *MemoApiHandler) DeleteMemo(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	if tk == nil {
		response.Failed(c, response.CodeUnauthorized)
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	if err := h.svc.DeleteMemo(c.Request.Context(), &memo.DeleteMemoRequest{
		ID:     id,
		UserID: tk.UserId,
	}); err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, "删除成功")
}
