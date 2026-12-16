package impl

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"periodical/conf"
	"periodical/internal/apps/invoice"
	"strings"
	"time"

	"github.com/rs/xid"
	"gorm.io/gorm"
)

const (
	uploadBaseDir  = "uploads/invoices"
	maxUploadBytes = 20 * 1024 * 1024 // 20MB
)

var allowedExts = map[string]bool{
	".pdf":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
	".ofd":  true,
}

type InvoiceImpl struct {
	db *gorm.DB
}

func NewInvoiceImpl() *InvoiceImpl {
	ins := &InvoiceImpl{
		db: conf.C().MySQL.GetConn(),
	}
	ins.ensureSchema()
	return ins
}

func (i *InvoiceImpl) ensureSchema() {
	createSQL := `CREATE TABLE IF NOT EXISTS invoices (
		id int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
		title varchar(200) NOT NULL COMMENT '发票抬头',
		tax_number varchar(64) NOT NULL DEFAULT '' COMMENT '纳税人识别号(税号)',
		invoice_type varchar(20) NOT NULL DEFAULT 'normal' COMMENT '发票类型：normal-普票，special-专票',
		content varchar(500) NOT NULL COMMENT '开票内容',
		amount decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '开票金额(元)',
		tax_amount decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '税费(元)',
		remark text COMMENT '备注说明',
		status tinyint(1) NOT NULL DEFAULT 0 COMMENT '开票状态：0-待开票，1-已开票，2-已驳回',
		reject_reason varchar(500) NOT NULL DEFAULT '' COMMENT '驳回原因',
		submitter_id int unsigned NOT NULL COMMENT '提交人用户ID',
		submitter_name varchar(64) NOT NULL DEFAULT '' COMMENT '提交人用户名',
		issuer_id int unsigned NOT NULL DEFAULT 0 COMMENT '开票人用户ID',
		issuer_name varchar(64) NOT NULL DEFAULT '' COMMENT '开票人用户名',
		issued_at int NOT NULL DEFAULT 0 COMMENT '发票开具时间(Unix时间戳)',
		file_path varchar(500) NOT NULL DEFAULT '' COMMENT '发票文件相对存储路径',
		file_name varchar(255) NOT NULL DEFAULT '' COMMENT '发票原始文件名',
		file_ext varchar(20) NOT NULL DEFAULT '' COMMENT '文件扩展名(pdf/png/jpg等)',
		file_size bigint NOT NULL DEFAULT 0 COMMENT '文件字节大小',
		created_at int NOT NULL DEFAULT 0 COMMENT '创建时间',
		updated_at int NOT NULL DEFAULT 0 COMMENT '更新时间',
		PRIMARY KEY (id),
		KEY idx_invoices_status (status),
		KEY idx_invoices_submitter (submitter_id),
		KEY idx_invoices_created_at (created_at),
		KEY idx_invoices_issued_at (issued_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='发票管理表';`
	if err := i.db.Exec(createSQL).Error; err != nil {
		log.Printf("自动初始化 invoices 表警告: %v", err)
	}
	if err := os.MkdirAll(uploadBaseDir, 0755); err != nil {
		log.Printf("初始化发票上传目录失败: %v", err)
	}
}

func parseDateRangeStart(dateStr string) (int64, bool) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return 0, false
	}
	t, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
	if err != nil {
		return 0, false
	}
	return t.Unix(), true
}

func parseDateRangeEnd(dateStr string) (int64, bool) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return 0, false
	}
	t, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
	if err != nil {
		return 0, false
	}
	return t.Add(24*time.Hour - time.Second).Unix(), true
}

func normalizeInvoiceType(t string) string {
	if strings.TrimSpace(t) == invoice.InvoiceTypeSpecial {
		return invoice.InvoiceTypeSpecial
	}
	return invoice.InvoiceTypeNormal
}

func roundMoney(val float64) float64 {
	return math.Round(val*100) / 100
}

func (i *InvoiceImpl) applyBaseFilter(db *gorm.DB, req *invoice.QueryInvoiceRequest) *gorm.DB {
	query := db.Model(&invoice.Invoice{})
	if !req.CanViewAll {
		query = query.Where("submitter_id = ?", req.CurrentUserID)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("(title LIKE ? OR tax_number LIKE ? OR content LIKE ? OR remark LIKE ?)", like, like, like, like)
	}
	if it := strings.TrimSpace(req.InvoiceType); it == invoice.InvoiceTypeNormal || it == invoice.InvoiceTypeSpecial {
		query = query.Where("invoice_type = ?", it)
	}
	if sub := strings.TrimSpace(req.SubmitterName); sub != "" && req.CanViewAll {
		query = query.Where("submitter_name LIKE ?", "%"+sub+"%")
	}
	if ts, ok := parseDateRangeStart(req.CreatedStart); ok {
		query = query.Where("created_at >= ?", ts)
	}
	if te, ok := parseDateRangeEnd(req.CreatedEnd); ok {
		query = query.Where("created_at <= ?", te)
	}
	if ts, ok := parseDateRangeStart(req.IssuedStart); ok {
		query = query.Where("issued_at >= ?", ts)
	}
	if te, ok := parseDateRangeEnd(req.IssuedEnd); ok {
		query = query.Where("issued_at > 0 AND issued_at <= ?", te)
	}
	return query
}

func (i *InvoiceImpl) QueryInvoices(ctx context.Context, req *invoice.QueryInvoiceRequest) (*invoice.QueryInvoiceResponse, error) {
	baseQuery := i.applyBaseFilter(i.db.WithContext(ctx), req)

	// 汇总统计：状态数量按视野范围统计，总金额与总税费按当前筛选（含状态）统计
	var statusStats []struct {
		Status int
		Cnt    int64
	}
	_ = baseQuery.Session(&gorm.Session{}).
		Select("status, COUNT(*) as cnt").
		Group("status").
		Scan(&statusStats).Error

	summary := invoice.InvoiceSummary{}
	for _, st := range statusStats {
		switch st.Status {
		case invoice.StatusPending:
			summary.PendingCount = st.Cnt
		case invoice.StatusIssued:
			summary.IssuedCount = st.Cnt
		case invoice.StatusRejected:
			summary.RejectedCount = st.Cnt
		}
	}

	listQuery := baseQuery.Session(&gorm.Session{})
	if req.Status != nil && (*req.Status == invoice.StatusPending || *req.Status == invoice.StatusIssued || *req.Status == invoice.StatusRejected) {
		listQuery = listQuery.Where("status = ?", *req.Status)
	}

	// 当月开票金额与税费汇总：始终统计当前自然月有效记录（排除已驳回），不受任何搜索/筛选条件影响
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()
	nextMonthStart := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location()).Unix()

	monthQuery := i.db.WithContext(ctx).Model(&invoice.Invoice{})
	if !req.CanViewAll {
		monthQuery = monthQuery.Where("submitter_id = ?", req.CurrentUserID)
	}
	monthQuery = monthQuery.
		Where("status != ?", invoice.StatusRejected).
		Where(
			"((issued_at > 0 AND issued_at >= ? AND issued_at < ?) OR (issued_at = 0 AND created_at >= ? AND created_at < ?))",
			monthStart, nextMonthStart, monthStart, nextMonthStart,
		)

	var moneySum struct {
		TotalAmount    float64
		TotalTaxAmount float64
	}
	_ = monthQuery.
		Select("COALESCE(SUM(amount), 0) as total_amount, COALESCE(SUM(tax_amount), 0) as total_tax_amount").
		Scan(&moneySum).Error
	summary.TotalAmount = roundMoney(moneySum.TotalAmount)
	summary.TotalTaxAmount = roundMoney(moneySum.TotalTaxAmount)

	var total int64
	if err := listQuery.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}

	items := make([]*invoice.Invoice, 0)
	if err := listQuery.Session(&gorm.Session{}).
		Order("CASE WHEN status = 0 THEN 0 WHEN status = 2 THEN 1 ELSE 2 END ASC, created_at DESC, id DESC").
		Offset(req.Offset()).
		Limit(req.PageSize).
		Find(&items).Error; err != nil {
		return nil, err
	}

	for _, item := range items {
		item.FillDerivedFields()
	}

	return &invoice.QueryInvoiceResponse{
		Total:   total,
		Items:   items,
		Summary: summary,
	}, nil
}

func (i *InvoiceImpl) GetInvoice(ctx context.Context, id int64, operatorID int64, canViewAll bool) (*invoice.Invoice, error) {
	if id <= 0 {
		return nil, errors.New("无效的发票ID")
	}
	var ins invoice.Invoice
	query := i.db.WithContext(ctx).Where("id = ?", id)
	if !canViewAll {
		query = query.Where("submitter_id = ?", operatorID)
	}
	if err := query.First(&ins).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票记录不存在或无权查看")
		}
		return nil, err
	}
	ins.FillDerivedFields()
	return &ins, nil
}

func (i *InvoiceImpl) CreateInvoice(ctx context.Context, req *invoice.CreateInvoiceRequest) (*invoice.Invoice, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("发票抬头不能为空")
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errors.New("开票内容不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("开票金额必须大于 0")
	}
	if req.TaxAmount < 0 {
		return nil, errors.New("税费不能为负数")
	}

	invType := normalizeInvoiceType(req.InvoiceType)
	taxNum := strings.TrimSpace(req.TaxNumber)
	if invType == invoice.InvoiceTypeSpecial && taxNum == "" {
		return nil, errors.New("开具专票时必须填写纳税人识别号（税号）")
	}

	now := time.Now().Unix()
	ins := &invoice.Invoice{
		Title:         title,
		TaxNumber:     taxNum,
		InvoiceType:   invType,
		Content:       content,
		Amount:        roundMoney(req.Amount),
		TaxAmount:     roundMoney(req.TaxAmount),
		Remark:        strings.TrimSpace(req.Remark),
		Status:        invoice.StatusPending,
		SubmitterID:   req.SubmitterID,
		SubmitterName: req.SubmitterName,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := i.db.WithContext(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	ins.FillDerivedFields()
	return ins, nil
}

func (i *InvoiceImpl) UpdateInvoice(ctx context.Context, req *invoice.UpdateInvoiceRequest) (*invoice.Invoice, error) {
	var existing invoice.Invoice
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票记录不存在")
		}
		return nil, err
	}

	isPrivileged := req.IsSuperAdmin || req.CanUpload
	if !isPrivileged && !req.CanViewAll && existing.SubmitterID != req.OperatorID {
		return nil, errors.New("无权编辑他人的开票申请")
	}
	if !isPrivileged && existing.Status == invoice.StatusIssued {
		return nil, errors.New("该发票已开具，无法修改；如需更正请联系开票财务处理")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("发票抬头不能为空")
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errors.New("开票内容不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("开票金额必须大于 0")
	}
	if req.TaxAmount < 0 {
		return nil, errors.New("税费不能为负数")
	}
	invType := normalizeInvoiceType(req.InvoiceType)
	taxNum := strings.TrimSpace(req.TaxNumber)
	if invType == invoice.InvoiceTypeSpecial && taxNum == "" {
		return nil, errors.New("开具专票时必须填写纳税人识别号（税号）")
	}

	now := time.Now().Unix()
	updates := map[string]interface{}{
		"title":        title,
		"tax_number":   taxNum,
		"invoice_type": invType,
		"content":      content,
		"amount":       roundMoney(req.Amount),
		"tax_amount":   roundMoney(req.TaxAmount),
		"remark":       strings.TrimSpace(req.Remark),
		"updated_at":   now,
	}

	// 若原状态为「已驳回」，编辑修正后自动重新进入「待开票」队列并清空驳回原因
	if existing.Status == invoice.StatusRejected {
		updates["status"] = invoice.StatusPending
		updates["reject_reason"] = ""
		existing.Status = invoice.StatusPending
		existing.RejectReason = ""
	}

	if err := i.db.WithContext(ctx).Model(&invoice.Invoice{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	existing.Title = title
	existing.TaxNumber = taxNum
	existing.InvoiceType = invType
	existing.Content = content
	existing.Amount = roundMoney(req.Amount)
	existing.TaxAmount = roundMoney(req.TaxAmount)
	existing.Remark = strings.TrimSpace(req.Remark)
	existing.UpdatedAt = now
	existing.FillDerivedFields()
	return &existing, nil
}

func (i *InvoiceImpl) UploadInvoiceFile(ctx context.Context, req *invoice.UploadInvoiceFileRequest) (*invoice.Invoice, error) {
	if req.ID <= 0 {
		return nil, errors.New("无效的发票ID")
	}
	ext := strings.ToLower(strings.TrimSpace(req.Ext))
	if !allowedExts[ext] {
		return nil, errors.New("仅支持上传 PDF、PNG、JPG、JPEG、WEBP 或 OFD 格式的发票文件")
	}
	if len(req.FileContent) == 0 || req.FileSize > maxUploadBytes {
		return nil, errors.New("发票文件不能为空且大小不能超过 20MB")
	}

	var existing invoice.Invoice
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票记录不存在")
		}
		return nil, err
	}

	monthDir := time.Now().Format("200601")
	saveDir := filepath.Join(uploadBaseDir, monthDir)
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return nil, fmt.Errorf("创建存储目录失败: %w", err)
	}

	storedName := fmt.Sprintf("inv_%d_%s%s", existing.ID, xid.New().String(), ext)
	relPath := filepath.ToSlash(filepath.Join(monthDir, storedName))
	absPath := filepath.Join(uploadBaseDir, monthDir, storedName)

	if err := os.WriteFile(absPath, req.FileContent, 0644); err != nil {
		return nil, fmt.Errorf("保存发票文件失败: %w", err)
	}

	oldFilePath := existing.FilePath
	now := time.Now().Unix()
	issuedAt := req.IssuedAt
	if issuedAt <= 0 {
		issuedAt = now
	}

	updates := map[string]interface{}{
		"status":        invoice.StatusIssued,
		"reject_reason": "",
		"issuer_id":     req.IssuerID,
		"issuer_name":   req.IssuerName,
		"issued_at":     issuedAt,
		"file_path":     relPath,
		"file_name":     req.OrigName,
		"file_ext":      strings.TrimPrefix(ext, "."),
		"file_size":     req.FileSize,
		"updated_at":    now,
	}
	if req.Remark != nil {
		updates["remark"] = strings.TrimSpace(*req.Remark)
		existing.Remark = strings.TrimSpace(*req.Remark)
	}

	if err := i.db.WithContext(ctx).Model(&invoice.Invoice{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		_ = os.Remove(absPath)
		return nil, err
	}

	// 若之前存在旧发票文件，安全删除释放空间
	if oldFilePath != "" && oldFilePath != relPath {
		i.safeRemoveFile(oldFilePath)
	}

	existing.Status = invoice.StatusIssued
	existing.RejectReason = ""
	existing.IssuerID = req.IssuerID
	existing.IssuerName = req.IssuerName
	existing.IssuedAt = issuedAt
	existing.FilePath = relPath
	existing.FileName = req.OrigName
	existing.FileExt = strings.TrimPrefix(ext, ".")
	existing.FileSize = req.FileSize
	existing.UpdatedAt = now
	existing.FillDerivedFields()
	return &existing, nil
}

func (i *InvoiceImpl) RejectInvoice(ctx context.Context, req *invoice.RejectInvoiceRequest) (*invoice.Invoice, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, errors.New("请填写驳回原因")
	}

	var existing invoice.Invoice
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票记录不存在")
		}
		return nil, err
	}
	if existing.Status == invoice.StatusIssued {
		return nil, errors.New("该发票已开具，不能驳回")
	}

	now := time.Now().Unix()
	updates := map[string]interface{}{
		"status":        invoice.StatusRejected,
		"reject_reason": reason,
		"issuer_id":     req.IssuerID,
		"issuer_name":   req.IssuerName,
		"updated_at":    now,
	}
	if err := i.db.WithContext(ctx).Model(&invoice.Invoice{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	existing.Status = invoice.StatusRejected
	existing.RejectReason = reason
	existing.IssuerID = req.IssuerID
	existing.IssuerName = req.IssuerName
	existing.UpdatedAt = now
	existing.FillDerivedFields()
	return &existing, nil
}

func (i *InvoiceImpl) DeleteInvoice(ctx context.Context, req *invoice.DeleteInvoiceRequest) error {
	var existing invoice.Invoice
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("发票记录不存在")
		}
		return err
	}

	isPrivileged := req.IsSuperAdmin || req.CanUpload
	if !isPrivileged && !req.CanViewAll && existing.SubmitterID != req.OperatorID {
		return errors.New("无权删除他人的开票申请")
	}
	if !isPrivileged && existing.Status == invoice.StatusIssued {
		return errors.New("该发票已开具，无法删除")
	}

	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).Delete(&invoice.Invoice{}).Error; err != nil {
		return err
	}
	if existing.FilePath != "" {
		i.safeRemoveFile(existing.FilePath)
	}
	return nil
}

func (i *InvoiceImpl) GetInvoiceFile(ctx context.Context, id int64, operatorID int64, canViewAll bool) (*invoice.GetInvoiceFileResult, error) {
	ins, err := i.GetInvoice(ctx, id, operatorID, canViewAll)
	if err != nil {
		return nil, err
	}
	if ins.FilePath == "" {
		return nil, errors.New("该记录尚未上传发票文件")
	}

	absPath, err := i.resolveSafePath(ins.FilePath)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(absPath); err != nil {
		return nil, errors.New("发票文件不存在或已被移除")
	}

	return &invoice.GetInvoiceFileResult{
		AbsPath:  absPath,
		FileName: ins.FileName,
		FileExt:  ins.FileExt,
		Title:    ins.Title,
		Amount:   ins.Amount,
	}, nil
}

func (i *InvoiceImpl) resolveSafePath(relPath string) (string, error) {
	cleanRel := filepath.Clean(filepath.FromSlash(relPath))
	if strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
		return "", errors.New("非法的文件路径")
	}
	baseAbs, err := filepath.Abs(uploadBaseDir)
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(filepath.Join(uploadBaseDir, cleanRel))
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(targetAbs, baseAbs+string(os.PathSeparator)) {
		return "", errors.New("非法的文件路径")
	}
	return targetAbs, nil
}

func (i *InvoiceImpl) safeRemoveFile(relPath string) {
	absPath, err := i.resolveSafePath(relPath)
	if err != nil {
		return
	}
	_ = os.Remove(absPath)
}
