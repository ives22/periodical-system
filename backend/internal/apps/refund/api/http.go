package api

import (
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"periodical/internal/apps/refund"
	"periodical/internal/apps/token"
	"periodical/internal/middleware"
	"periodical/internal/response"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type RefundApiHandler struct {
	svc refund.Service
}

func NewRefundApiHandler(svc refund.Service) *RefundApiHandler {
	return &RefundApiHandler{
		svc: svc,
	}
}

func (h *RefundApiHandler) Registry(r gin.IRouter, tokenSvc token.Service) {
	v1 := r.Group("v1/refund")
	v1.Use(middleware.Auth(tokenSvc))

	v1.POST("/list", middleware.RequirePermission("refund:query"), h.QueryRefunds)
	v1.GET("/:id", middleware.RequirePermission("refund:query"), h.GetRefund)
	v1.POST("", middleware.RequirePermission("refund:create"), h.CreateRefund)
	v1.PUT("/:id", middleware.RequirePermission("refund:update"), h.UpdateRefund)
	v1.POST("/:id/voucher", middleware.RequirePermission("refund:process"), h.UploadVoucher)
	v1.POST("/:id/reject", middleware.RequirePermission("refund:process"), h.RejectRefund)
	v1.GET("/:id/file", middleware.RequirePermission("refund:download"), h.ServeRefundFile)
	v1.DELETE("/:id", middleware.RequirePermission("refund:delete"), h.DeleteRefund)
}

func canViewAllRefunds(tk *token.Token) bool {
	if tk == nil {
		return false
	}
	return tk.IsSuperAdmin || tk.HasPermission("refund:view_all") || tk.HasPermission("refund:process")
}

func readFormFile(c *gin.Context, fieldName string) (*refund.UploadedFile, error) {
	fh, err := c.FormFile(fieldName)
	if err != nil {
		return nil, nil
	}
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	content, err := io.ReadAll(io.LimitReader(f, 20*1024*1024+1))
	if err != nil {
		return nil, err
	}
	return &refund.UploadedFile{
		OrigName: fh.Filename,
		Ext:      filepath.Ext(fh.Filename),
		Size:     int64(len(content)),
		Content:  content,
	}, nil
}

func (h *RefundApiHandler) QueryRefunds(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := refund.NewQueryRefundRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.CurrentUserID = tk.UserId
	req.CanViewAll = canViewAllRefunds(tk)

	res, err := h.svc.QueryRefunds(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *RefundApiHandler) GetRefund(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	ins, err := h.svc.GetRefund(c.Request.Context(), id, tk.UserId, canViewAllRefunds(tk))
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *RefundApiHandler) CreateRefund(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	req := &refund.CreateRefundRequest{
		SubmitterID:   tk.UserId,
		SubmitterName: tk.UserName,
	}

	ct := c.GetHeader("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		req.ArticleInfo = c.PostForm("article_info")
		req.RefundAmount, _ = strconv.ParseFloat(strings.TrimSpace(c.PostForm("refund_amount")), 64)
		req.RefundChannel = c.PostForm("refund_channel")
		req.PayeeName = c.PostForm("payee_name")
		req.RefundAccount = c.PostForm("refund_account")
		req.RefundReason = c.PostForm("refund_reason")
		req.Remark = c.PostForm("remark")

		qrFile, err := readFormFile(c, "qrcode_file")
		if err != nil {
			response.FailedWhitMsg(c, response.CodeServerBusy, "读取收款码1文件失败")
			return
		}
		req.QrcodeFile = qrFile

		qrFile2, err := readFormFile(c, "qrcode_file_2")
		if err != nil {
			response.FailedWhitMsg(c, response.CodeServerBusy, "读取收款码2文件失败")
			return
		}
		req.QrcodeFile2 = qrFile2
	} else {
		var body struct {
			ArticleInfo   string  `json:"article_info"`
			RefundAmount  float64 `json:"refund_amount"`
			RefundChannel string  `json:"refund_channel"`
			PayeeName     string  `json:"payee_name"`
			RefundAccount string  `json:"refund_account"`
			RefundReason  string  `json:"refund_reason"`
			Remark        string  `json:"remark"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Failed(c, response.CodeInvalidParam)
			return
		}
		req.ArticleInfo = body.ArticleInfo
		req.RefundAmount = body.RefundAmount
		req.RefundChannel = body.RefundChannel
		req.PayeeName = body.PayeeName
		req.RefundAccount = body.RefundAccount
		req.RefundReason = body.RefundReason
		req.Remark = body.Remark
	}

	ins, err := h.svc.CreateRefund(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *RefundApiHandler) UpdateRefund(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	req := &refund.UpdateRefundRequest{
		ID:           id,
		OperatorID:   tk.UserId,
		CanProcess:   tk.HasPermission("refund:process"),
		CanViewAll:   canViewAllRefunds(tk),
		IsSuperAdmin: tk.IsSuperAdmin,
	}

	ct := c.GetHeader("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		req.ArticleInfo = c.PostForm("article_info")
		req.RefundAmount, _ = strconv.ParseFloat(strings.TrimSpace(c.PostForm("refund_amount")), 64)
		req.RefundChannel = c.PostForm("refund_channel")
		req.PayeeName = c.PostForm("payee_name")
		req.RefundAccount = c.PostForm("refund_account")
		req.RefundReason = c.PostForm("refund_reason")
		req.Remark = c.PostForm("remark")
		req.RemoveQrcode = c.PostForm("remove_qrcode") == "1" || c.PostForm("remove_qrcode") == "true"
		req.RemoveQrcode2 = c.PostForm("remove_qrcode2") == "1" || c.PostForm("remove_qrcode2") == "true"

		qrFile, err := readFormFile(c, "qrcode_file")
		if err != nil {
			response.FailedWhitMsg(c, response.CodeServerBusy, "读取收款码1文件失败")
			return
		}
		req.QrcodeFile = qrFile

		qrFile2, err := readFormFile(c, "qrcode_file_2")
		if err != nil {
			response.FailedWhitMsg(c, response.CodeServerBusy, "读取收款码2文件失败")
			return
		}
		req.QrcodeFile2 = qrFile2
	} else {
		var body struct {
			ArticleInfo   string  `json:"article_info"`
			RefundAmount  float64 `json:"refund_amount"`
			RefundChannel string  `json:"refund_channel"`
			PayeeName     string  `json:"payee_name"`
			RefundAccount string  `json:"refund_account"`
			RefundReason  string  `json:"refund_reason"`
			Remark        string  `json:"remark"`
			RemoveQrcode  bool    `json:"remove_qrcode"`
			RemoveQrcode2 bool    `json:"remove_qrcode2"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Failed(c, response.CodeInvalidParam)
			return
		}
		req.ArticleInfo = body.ArticleInfo
		req.RefundAmount = body.RefundAmount
		req.RefundChannel = body.RefundChannel
		req.PayeeName = body.PayeeName
		req.RefundAccount = body.RefundAccount
		req.RefundReason = body.RefundReason
		req.Remark = body.Remark
		req.RemoveQrcode = body.RemoveQrcode
		req.RemoveQrcode2 = body.RemoveQrcode2
	}

	ins, err := h.svc.UpdateRefund(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *RefundApiHandler) UploadVoucher(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}

	fileObj, err := readFormFile(c, "file")
	if err != nil || fileObj == nil {
		response.FailedWhitMsg(c, response.CodeInvalidParam, "请选择要上传的退款打款凭证（图片或 PDF）")
		return
	}

	var refundedAt int64
	if rawDate := strings.TrimSpace(c.PostForm("refunded_at")); rawDate != "" {
		if ts, parseErr := strconv.ParseInt(rawDate, 10, 64); parseErr == nil && ts > 0 {
			refundedAt = ts
		} else if t, parseErr := time.ParseInLocation("2006-01-02 15:04:05", rawDate, time.Local); parseErr == nil {
			refundedAt = t.Unix()
		} else if t, parseErr := time.ParseInLocation("2006-01-02", rawDate, time.Local); parseErr == nil {
			refundedAt = t.Unix()
		}
	}

	var remarkPtr *string
	if remarkVal, exists := c.GetPostForm("remark"); exists {
		remarkPtr = &remarkVal
	}

	ins, err := h.svc.UploadVoucher(c.Request.Context(), &refund.UploadVoucherRequest{
		ID:            id,
		ProcessorID:   tk.UserId,
		ProcessorName: tk.UserName,
		RefundedAt:    refundedAt,
		Remark:        remarkPtr,
		File:          fileObj,
	})
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *RefundApiHandler) RejectRefund(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req := &refund.RejectRefundRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	req.ID = id
	req.ProcessorID = tk.UserId
	req.ProcessorName = tk.UserName

	ins, err := h.svc.RejectRefund(c.Request.Context(), req)
	if err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, ins)
}

func (h *RefundApiHandler) DeleteRefund(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	if err := h.svc.DeleteRefund(c.Request.Context(), &refund.DeleteRefundRequest{
		ID:           id,
		OperatorID:   tk.UserId,
		CanProcess:   tk.HasPermission("refund:process"),
		CanViewAll:   canViewAllRefunds(tk),
		IsSuperAdmin: tk.IsSuperAdmin,
	}); err != nil {
		response.FailedWhitMsg(c, response.CodeServerBusy, err.Error())
		return
	}
	response.Success(c, "删除成功")
}

func (h *RefundApiHandler) ServeRefundFile(c *gin.Context) {
	tk := middleware.GetTokenFromCtx(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Failed(c, response.CodeInvalidParam)
		return
	}
	kind := c.DefaultQuery("kind", "voucher")
	res, err := h.svc.GetRefundFile(c.Request.Context(), id, kind, tk.UserId, canViewAllRefunds(tk))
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

	prefix := "退款凭证"
	if res.Kind == "qrcode" {
		prefix = "收款码1"
	} else if res.Kind == "qrcode2" {
		prefix = "收款码2"
	}
	shortArticle := res.ArticleInfo
	if len([]rune(shortArticle)) > 24 {
		shortArticle = string([]rune(shortArticle)[:24])
	}
	safeTitle := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_").Replace(shortArticle)
	friendlyName := fmt.Sprintf("%s_%s_%.2f元.%s", prefix, safeTitle, res.RefundAmount, ext)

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
