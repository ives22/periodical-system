package api

import (
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"periodical/internal/apps/invoice"
	"periodical/internal/apps/token"
	"periodical/internal/middleware"
	"periodical/internal/response"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type InvoiceApiHandler struct {
	svc invoice.Service
}

func NewInvoiceApiHandler(svc invoice.Service) *InvoiceApiHandler {
	return &InvoiceApiHandler{
		svc: svc,
	}
}

func (h *InvoiceApiHandler) Registry(r gin.IRouter, tokenSvc token.Service) {
	v1 := r.Group("v1/invoice")
	v1.Use(middleware.Auth(tokenSvc))

	v1.POST("/list", middleware.RequirePermission("invoice:query"), h.QueryInvoices)
	v1.GET("/:id", middleware.RequirePermission("invoice:query"), h.GetInvoice)
	v1.POST("", middleware.RequirePermission("invoice:create"), h.CreateInvoice)
	v1.PUT("/:id", middleware.RequirePermission("invoice:update"), h.UpdateInvoice)
	v1.POST("/:id/upload", middleware.RequirePermission("invoice:upload"), h.UploadInvoiceFile)
	v1.POST("/:id/reject", middleware.RequirePermission("invoice:upload"), h.RejectInvoice)
	v1.GET("/:id/file", middleware.RequirePermission("invoice:download"), h.ServeInvoiceFile)
	v1.DELETE("/:id", middleware.RequirePermission("invoice:delete"), h.DeleteInvoice)
}

func canViewAllInvoices(tk *token.Token) bool {
	if tk == nil {
		return false
	}
	return tk.IsSuperAdmin || tk.HasPermission("invoice:view_all") || tk.HasPermission("invoice:upload")
}

func (h *InvoiceApiHandler) QueryInvoices(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := invoice.NewQueryInvoiceRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.CurrentUserID = tk.UserId
	req.CanViewAll = canViewAllInvoices(tk)

	res, err := h.svc.QueryInvoices(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *InvoiceApiHandler) GetInvoice(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	ins, err := h.svc.GetInvoice(c.Request.Context(), id, tk.UserId, canViewAllInvoices(tk))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *InvoiceApiHandler) CreateInvoice(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := &invoice.CreateInvoiceRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.SubmitterID = tk.UserId
	req.SubmitterName = tk.UserName

	ins, err := h.svc.CreateInvoice(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *InvoiceApiHandler) UpdateInvoice(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	req := &invoice.UpdateInvoiceRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ID = id
	req.OperatorID = tk.UserId
	req.CanUpload = tk.HasPermission("invoice:upload")
	req.CanViewAll = canViewAllInvoices(tk)
	req.IsSuperAdmin = tk.IsSuperAdmin

	ins, err := h.svc.UpdateInvoice(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *InvoiceApiHandler) UploadInvoiceFile(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.FailedWhitMsg(c, response.CodeInvalidParam, "请选择要上传的发票文件（图片或 PDF）")
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, "读取上传文件失败")
		return
	}
	defer f.Close()

	content, err := io.ReadAll(io.LimitReader(f, 20*1024*1024+1))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, "读取上传文件内容失败")
		return
	}

	var issuedAt int64
	if rawDate := strings.TrimSpace(c.PostForm("issued_at")); rawDate != "" {
		if ts, parseErr := strconv.ParseInt(rawDate, 10, 64); parseErr == nil && ts > 0 {
			issuedAt = ts
		} else if t, parseErr := time.ParseInLocation("2006-01-02 15:04:05", rawDate, time.Local); parseErr == nil {
			issuedAt = t.Unix()
		} else if t, parseErr := time.ParseInLocation("2006-01-02", rawDate, time.Local); parseErr == nil {
			issuedAt = t.Unix()
		}
	}

	var remarkPtr *string
	if remarkVal, exists := c.GetPostForm("remark"); exists {
		remarkPtr = &remarkVal
	}

	ins, err := h.svc.UploadInvoiceFile(c.Request.Context(), &invoice.UploadInvoiceFileRequest{
		ID:          id,
		IssuerID:    tk.UserId,
		IssuerName:  tk.UserName,
		IssuedAt:    issuedAt,
		Remark:      remarkPtr,
		OrigName:    fileHeader.Filename,
		Ext:         filepath.Ext(fileHeader.Filename),
		FileSize:    int64(len(content)),
		FileContent: content,
	})
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *InvoiceApiHandler) RejectInvoice(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	req := &invoice.RejectInvoiceRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ID = id
	req.IssuerID = tk.UserId
	req.IssuerName = tk.UserName

	ins, err := h.svc.RejectInvoice(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *InvoiceApiHandler) DeleteInvoice(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	if err := h.svc.DeleteInvoice(c.Request.Context(), &invoice.DeleteInvoiceRequest{
		ID:           id,
		OperatorID:   tk.UserId,
		CanUpload:    tk.HasPermission("invoice:upload"),
		CanViewAll:   canViewAllInvoices(tk),
		IsSuperAdmin: tk.IsSuperAdmin,
	}); err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, "删除成功")
}

func (h *InvoiceApiHandler) ServeInvoiceFile(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	res, err := h.svc.GetInvoiceFile(c.Request.Context(), id, tk.UserId, canViewAllInvoices(tk))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}

	ext := strings.ToLower(strings.TrimPrefix(res.FileExt, "."))
	contentType := "application/octet-stream"
	switch ext {
	case "pdf":
		contentType = "application/pdf"
	case "png":
		contentType = "image/png"
	case "jpg", "jpeg":
		contentType = "image/jpeg"
	case "webp":
		contentType = "image/webp"
	}

	safeTitle := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_").Replace(res.Title)
	friendlyName := fmt.Sprintf("发票_%s_%.2f元.%s", safeTitle, res.Amount, ext)
	if safeTitle == "" && res.FileName != "" {
		friendlyName = res.FileName
	}

	mode := strings.ToLower(strings.TrimSpace(c.DefaultQuery("mode", "preview")))
	disposition := "inline"
	if mode == "download" {
		disposition = "attachment"
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("%s; filename*=UTF-8''%s", disposition, url.PathEscape(friendlyName)))
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(res.AbsPath)
}
