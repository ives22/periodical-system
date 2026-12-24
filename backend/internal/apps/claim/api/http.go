package api

import (
	"net/http"
	"net/url"
	"periodical/internal/apps/claim"
	"periodical/internal/apps/token"
	"periodical/internal/middleware"
	"periodical/internal/response"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ClaimApiHandler struct {
	svc claim.Service
}

func NewClaimApiHandler(svc claim.Service) *ClaimApiHandler {
	return &ClaimApiHandler{svc: svc}
}

func (h *ClaimApiHandler) Registry(r gin.IRouter, tokenSvc token.Service) {
	v1 := r.Group("v1/claim")
	v1.Use(middleware.Auth(tokenSvc))
	{
		v1.POST("/list", middleware.RequirePermission("claim:query"), h.QueryClaims)
		v1.GET("/options", middleware.RequirePermission("claim:create"), h.ListLinkOptions)
		v1.GET("/stats/submitters", middleware.RequirePermission("claim:query"), h.ListSubmitterStats)
		v1.GET("/export", middleware.RequirePermission("claim:export"), h.ExportClaimsCSV)
		v1.GET("/:id", middleware.RequirePermission("claim:query"), h.GetClaimDetail)
		v1.POST("", middleware.RequirePermission("claim:create"), h.CreateClaim)
		v1.PUT("/:id", middleware.RequirePermission("claim:update"), h.UpdateClaim)
		v1.POST("/:id/confirm", middleware.RequirePermission("claim:confirm"), h.ConfirmClaim)
		v1.POST("/batch-confirm", middleware.RequirePermission("claim:confirm"), h.BatchConfirmClaims)
		v1.DELETE("/:id", middleware.RequirePermission("claim:delete"), h.DeleteClaim)
	}
}

func canViewAllClaims(tk *token.Token) bool {
	if tk == nil {
		return false
	}
	return tk.IsSuperAdmin || tk.HasPermission("claim:view_all") || tk.HasPermission("claim:confirm")
}

func (h *ClaimApiHandler) QueryClaims(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := claim.NewQueryClaimRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.CurrentUserID = tk.UserId
	req.CanViewAll = canViewAllClaims(tk)

	res, err := h.svc.QueryClaims(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *ClaimApiHandler) GetClaimDetail(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	res, err := h.svc.GetClaimDetail(c.Request.Context(), id, tk.UserId, canViewAllClaims(tk))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *ClaimApiHandler) ListLinkOptions(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	keyword := c.Query("keyword")
	opts, err := h.svc.ListLinkOptions(c.Request.Context(), keyword, tk.UserId, canViewAllClaims(tk))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, opts)
}

func (h *ClaimApiHandler) ListSubmitterStats(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	bizMonth := c.Query("biz_month")
	stats, err := h.svc.ListSubmitterStats(c.Request.Context(), bizMonth, tk.UserId, canViewAllClaims(tk))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, stats)
}

func (h *ClaimApiHandler) CreateClaim(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := &claim.CreateClaimRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.SubmitterID = tk.UserId
	req.SubmitterName = tk.UserName
	req.CanViewAll = canViewAllClaims(tk)

	ins, err := h.svc.CreateClaim(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *ClaimApiHandler) UpdateClaim(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req := &claim.UpdateClaimRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ID = id
	req.OperatorID = tk.UserId
	req.CanConfirm = tk.HasPermission("claim:confirm")
	req.CanViewAll = canViewAllClaims(tk)
	req.IsSuperAdmin = tk.IsSuperAdmin

	ins, err := h.svc.UpdateClaim(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *ClaimApiHandler) ConfirmClaim(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req := &claim.ConfirmClaimRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ID = id
	req.ConfirmerID = tk.UserId
	req.ConfirmerName = tk.UserName

	ins, err := h.svc.ConfirmClaim(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *ClaimApiHandler) BatchConfirmClaims(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := &claim.BatchConfirmRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ConfirmerID = tk.UserId
	req.ConfirmerName = tk.UserName

	affected, err := h.svc.BatchConfirmClaims(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, gin.H{"affected": affected})
}

func (h *ClaimApiHandler) DeleteClaim(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	if err := h.svc.DeleteClaim(c.Request.Context(), &claim.DeleteClaimRequest{
		ID:           id,
		OperatorID:   tk.UserId,
		CanConfirm:   tk.HasPermission("claim:confirm"),
		CanViewAll:   canViewAllClaims(tk),
		IsSuperAdmin: tk.IsSuperAdmin,
	}); err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, gin.H{"id": id})
}

func (h *ClaimApiHandler) ExportClaimsCSV(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := claim.NewQueryClaimRequest()
	req.BizMonth = strings.TrimSpace(c.Query("biz_month"))
	req.Keyword = strings.TrimSpace(c.Query("keyword"))
	req.RecordType = strings.TrimSpace(c.Query("record_type"))
	req.SubmitterName = strings.TrimSpace(c.Query("submitter_name"))
	if rawStatus := strings.TrimSpace(c.Query("confirm_status")); rawStatus != "" {
		if st, err := strconv.Atoi(rawStatus); err == nil {
			req.ConfirmStatus = &st
		}
	}
	req.CurrentUserID = tk.UserId
	req.CanViewAll = canViewAllClaims(tk)

	data, filename, err := h.svc.ExportClaimsCSV(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	encoded := url.PathEscape(filename)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=\""+encoded+"\"; filename*=UTF-8''"+encoded)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}
