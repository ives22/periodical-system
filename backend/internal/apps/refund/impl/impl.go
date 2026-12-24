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
	"periodical/internal/apps/refund"
	"strings"
	"time"

	"github.com/rs/xid"
	"gorm.io/gorm"
)

const (
	uploadBaseDir  = "uploads/refunds"
	maxUploadBytes = 20 * 1024 * 1024 // 20MB
)

var allowedQrcodeExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
}

var allowedVoucherExts = map[string]bool{
	".pdf":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
}

type RefundImpl struct {
	db *gorm.DB
}

func NewRefundImpl() *RefundImpl {
	ins := &RefundImpl{
		db: conf.C().MySQL.GetConn(),
	}
	ins.ensureSchema()
	return ins
}

func (i *RefundImpl) ensureSchema() {
	createSQL := `CREATE TABLE IF NOT EXISTS refunds (
		id int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
		article_info varchar(500) NOT NULL COMMENT '文章信息(标题/作者/目标期刊等)',
		refund_amount decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '退款金额(元)',
		refund_channel varchar(20) NOT NULL DEFAULT 'wechat' COMMENT '退款方式：wechat/alipay/bank/other',
		payee_name varchar(64) NOT NULL DEFAULT '' COMMENT '收款人姓名',
		refund_account varchar(255) NOT NULL DEFAULT '' COMMENT '退款账号文本(支付宝号/银行卡及开户行等)',
		refund_reason varchar(255) NOT NULL DEFAULT '' COMMENT '退款原因',
		remark text COMMENT '备注说明',
		status tinyint(1) NOT NULL DEFAULT 0 COMMENT '状态：0-待退款，1-已退款，2-已驳回',
		reject_reason varchar(500) NOT NULL DEFAULT '' COMMENT '驳回原因',
		submitter_id int unsigned NOT NULL COMMENT '提交人用户ID',
		submitter_name varchar(64) NOT NULL DEFAULT '' COMMENT '提交人用户名',
		processor_id int unsigned NOT NULL DEFAULT 0 COMMENT '财务处理人ID',
		processor_name varchar(64) NOT NULL DEFAULT '' COMMENT '财务处理人用户名',
		refunded_at int NOT NULL DEFAULT 0 COMMENT '实际退款时间(Unix时间戳)',
		qrcode_file_path varchar(500) NOT NULL DEFAULT '' COMMENT '收款码图片1存储路径',
		qrcode_file_name varchar(255) NOT NULL DEFAULT '' COMMENT '收款码图片1原始文件名',
		qrcode_file_ext varchar(20) NOT NULL DEFAULT '' COMMENT '收款码图片1扩展名',
		qrcode_file_size bigint NOT NULL DEFAULT 0 COMMENT '收款码图片1字节大小',
		qrcode2_file_path varchar(500) NOT NULL DEFAULT '' COMMENT '收款码图片2存储路径',
		qrcode2_file_name varchar(255) NOT NULL DEFAULT '' COMMENT '收款码图片2原始文件名',
		qrcode2_file_ext varchar(20) NOT NULL DEFAULT '' COMMENT '收款码图片2扩展名',
		qrcode2_file_size bigint NOT NULL DEFAULT 0 COMMENT '收款码图片2字节大小',
		voucher_file_path varchar(500) NOT NULL DEFAULT '' COMMENT '打款凭证存储路径',
		voucher_file_name varchar(255) NOT NULL DEFAULT '' COMMENT '打款凭证原始文件名',
		voucher_file_ext varchar(20) NOT NULL DEFAULT '' COMMENT '打款凭证扩展名',
		voucher_file_size bigint NOT NULL DEFAULT 0 COMMENT '打款凭证字节大小',
		created_at int NOT NULL DEFAULT 0 COMMENT '创建时间',
		updated_at int NOT NULL DEFAULT 0 COMMENT '更新时间',
		PRIMARY KEY (id),
		KEY idx_refunds_status (status),
		KEY idx_refunds_submitter (submitter_id),
		KEY idx_refunds_created_at (created_at),
		KEY idx_refunds_refunded_at (refunded_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='退款申请表';`
	if err := i.db.Exec(createSQL).Error; err != nil {
		log.Printf("自动初始化 refunds 表警告: %v", err)
	}
	// 幂等补齐第二张收款码图片字段（兼容存量表平滑升级）
	extraCols := []struct {
		Name string
		DDL  string
	}{
		{"qrcode2_file_path", "ALTER TABLE refunds ADD COLUMN qrcode2_file_path varchar(500) NOT NULL DEFAULT '' COMMENT '收款码图片2存储路径' AFTER qrcode_file_size"},
		{"qrcode2_file_name", "ALTER TABLE refunds ADD COLUMN qrcode2_file_name varchar(255) NOT NULL DEFAULT '' COMMENT '收款码图片2原始文件名' AFTER qrcode2_file_path"},
		{"qrcode2_file_ext", "ALTER TABLE refunds ADD COLUMN qrcode2_file_ext varchar(20) NOT NULL DEFAULT '' COMMENT '收款码图片2扩展名' AFTER qrcode2_file_name"},
		{"qrcode2_file_size", "ALTER TABLE refunds ADD COLUMN qrcode2_file_size bigint NOT NULL DEFAULT 0 COMMENT '收款码图片2字节大小' AFTER qrcode2_file_ext"},
	}
	for _, col := range extraCols {
		var cnt int64
		_ = i.db.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'refunds' AND COLUMN_NAME = ?`, col.Name).Scan(&cnt).Error
		if cnt == 0 {
			if err := i.db.Exec(col.DDL).Error; err != nil {
				log.Printf("补齐 refunds.%s 字段警告: %v", col.Name, err)
			}
		}
	}
	if err := os.MkdirAll(uploadBaseDir, 0755); err != nil {
		log.Printf("初始化退款附件目录失败: %v", err)
	}
}

func normalizeChannel(ch string) string {
	switch strings.TrimSpace(ch) {
	case refund.ChannelWechat, refund.ChannelAlipay, refund.ChannelBank, refund.ChannelOther:
		return strings.TrimSpace(ch)
	default:
		return refund.ChannelWechat
	}
}

func roundMoney(val float64) float64 {
	return math.Round(val*100) / 100
}

func parseDateStart(dateStr string) (int64, bool) {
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

func parseDateEnd(dateStr string) (int64, bool) {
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

func (i *RefundImpl) applyBaseFilter(db *gorm.DB, req *refund.QueryRefundRequest) *gorm.DB {
	query := db.Model(&refund.Refund{})
	if !req.CanViewAll {
		query = query.Where("submitter_id = ?", req.CurrentUserID)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("(article_info LIKE ? OR payee_name LIKE ? OR refund_account LIKE ? OR refund_reason LIKE ? OR remark LIKE ?)", like, like, like, like, like)
	}
	if ch := strings.TrimSpace(req.RefundChannel); ch != "" {
		query = query.Where("refund_channel = ?", ch)
	}
	if sub := strings.TrimSpace(req.SubmitterName); sub != "" && req.CanViewAll {
		query = query.Where("submitter_name LIKE ?", "%"+sub+"%")
	}
	if ts, ok := parseDateStart(req.CreatedStart); ok {
		query = query.Where("created_at >= ?", ts)
	}
	if te, ok := parseDateEnd(req.CreatedEnd); ok {
		query = query.Where("created_at <= ?", te)
	}
	return query
}

func (i *RefundImpl) QueryRefunds(ctx context.Context, req *refund.QueryRefundRequest) (*refund.QueryRefundResponse, error) {
	baseQuery := i.applyBaseFilter(i.db.WithContext(ctx), req)

	// 1. 状态分布统计（按权限视野范围统计）
	statusScope := i.db.WithContext(ctx).Model(&refund.Refund{})
	if !req.CanViewAll {
		statusScope = statusScope.Where("submitter_id = ?", req.CurrentUserID)
	}
	var statusStats []struct {
		Status int
		Cnt    int64
	}
	_ = statusScope.Select("status, COUNT(*) as cnt").Group("status").Scan(&statusStats).Error

	summary := refund.RefundSummary{}
	for _, st := range statusStats {
		switch st.Status {
		case refund.StatusPending:
			summary.PendingCount = st.Cnt
		case refund.StatusRefunded:
			summary.RefundedCount = st.Cnt
		case refund.StatusRejected:
			summary.RejectedCount = st.Cnt
		}
	}

	// 2. 当月退款总金额与笔数（固定统计当前自然月有效记录，排除已驳回，不受筛选条件影响）
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()
	nextMonthStart := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location()).Unix()

	monthQuery := i.db.WithContext(ctx).Model(&refund.Refund{})
	if !req.CanViewAll {
		monthQuery = monthQuery.Where("submitter_id = ?", req.CurrentUserID)
	}
	monthQuery = monthQuery.
		Where("status != ?", refund.StatusRejected).
		Where(
			"((refunded_at > 0 AND refunded_at >= ? AND refunded_at < ?) OR (refunded_at = 0 AND created_at >= ? AND created_at < ?))",
			monthStart, nextMonthStart, monthStart, nextMonthStart,
		)

	var monthStat struct {
		TotalAmount float64
		TotalCount  int64
	}
	_ = monthQuery.
		Select("COALESCE(SUM(refund_amount), 0) as total_amount, COUNT(*) as total_count").
		Scan(&monthStat).Error
	summary.MonthTotalAmount = roundMoney(monthStat.TotalAmount)
	summary.MonthTotalCount = monthStat.TotalCount

	// 3. 分页列表查询
	listQuery := baseQuery.Session(&gorm.Session{})
	if req.Status != nil && (*req.Status == refund.StatusPending || *req.Status == refund.StatusRefunded || *req.Status == refund.StatusRejected) {
		listQuery = listQuery.Where("status = ?", *req.Status)
	}

	var total int64
	if err := listQuery.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}

	items := make([]*refund.Refund, 0)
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

	return &refund.QueryRefundResponse{
		Total:   total,
		Items:   items,
		Summary: summary,
	}, nil
}

func (i *RefundImpl) GetRefund(ctx context.Context, id int64, operatorID int64, canViewAll bool) (*refund.Refund, error) {
	if id <= 0 {
		return nil, errors.New("无效的退款记录ID")
	}
	var ins refund.Refund
	query := i.db.WithContext(ctx).Where("id = ?", id)
	if !canViewAll {
		query = query.Where("submitter_id = ?", operatorID)
	}
	if err := query.First(&ins).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("退款记录不存在或无权查看")
		}
		return nil, err
	}
	ins.FillDerivedFields()
	return &ins, nil
}

func (i *RefundImpl) saveUploadedFile(prefix string, f *refund.UploadedFile, allowed map[string]bool) (relPath string, extClean string, err error) {
	if f == nil || len(f.Content) == 0 {
		return "", "", errors.New("上传文件内容为空")
	}
	if f.Size > maxUploadBytes || int64(len(f.Content)) > maxUploadBytes {
		return "", "", errors.New("单个文件大小不能超过 20MB")
	}
	ext := strings.ToLower(strings.TrimSpace(f.Ext))
	if !allowed[ext] {
		return "", "", errors.New("不支持的文件格式")
	}

	monthDir := time.Now().Format("200601")
	saveDir := filepath.Join(uploadBaseDir, monthDir)
	if mkErr := os.MkdirAll(saveDir, 0755); mkErr != nil {
		return "", "", fmt.Errorf("创建存储目录失败: %w", mkErr)
	}

	storedName := fmt.Sprintf("%s_%s%s", prefix, xid.New().String(), ext)
	relPath = filepath.ToSlash(filepath.Join(monthDir, storedName))
	absPath := filepath.Join(uploadBaseDir, monthDir, storedName)
	if wErr := os.WriteFile(absPath, f.Content, 0644); wErr != nil {
		return "", "", fmt.Errorf("写入文件失败: %w", wErr)
	}
	return relPath, strings.TrimPrefix(ext, "."), nil
}

func (i *RefundImpl) CreateRefund(ctx context.Context, req *refund.CreateRefundRequest) (*refund.Refund, error) {
	articleInfo := strings.TrimSpace(req.ArticleInfo)
	if articleInfo == "" {
		return nil, errors.New("文章信息不能为空")
	}
	if req.RefundAmount <= 0 {
		return nil, errors.New("退款金额必须大于 0")
	}
	account := strings.TrimSpace(req.RefundAccount)
	if account == "" && req.QrcodeFile == nil && req.QrcodeFile2 == nil {
		return nil, errors.New("请填写退款账号或上传收款码图片（至少提供一项）")
	}

	var qrRelPath, qrExt, qrOrigName string
	var qrSize int64
	if req.QrcodeFile != nil {
		rel, ext, err := i.saveUploadedFile("qr1", req.QrcodeFile, allowedQrcodeExts)
		if err != nil {
			return nil, fmt.Errorf("收款码1上传失败: %w", err)
		}
		qrRelPath = rel
		qrExt = ext
		qrOrigName = req.QrcodeFile.OrigName
		qrSize = req.QrcodeFile.Size
	}

	var qr2RelPath, qr2Ext, qr2OrigName string
	var qr2Size int64
	if req.QrcodeFile2 != nil {
		rel, ext, err := i.saveUploadedFile("qr2", req.QrcodeFile2, allowedQrcodeExts)
		if err != nil {
			if qrRelPath != "" {
				i.safeRemoveFile(qrRelPath)
			}
			return nil, fmt.Errorf("收款码2上传失败: %w", err)
		}
		qr2RelPath = rel
		qr2Ext = ext
		qr2OrigName = req.QrcodeFile2.OrigName
		qr2Size = req.QrcodeFile2.Size
	}

	now := time.Now().Unix()
	ins := &refund.Refund{
		ArticleInfo:     articleInfo,
		RefundAmount:    roundMoney(req.RefundAmount),
		RefundChannel:   normalizeChannel(req.RefundChannel),
		PayeeName:       strings.TrimSpace(req.PayeeName),
		RefundAccount:   account,
		RefundReason:    strings.TrimSpace(req.RefundReason),
		Remark:          strings.TrimSpace(req.Remark),
		Status:          refund.StatusPending,
		SubmitterID:     req.SubmitterID,
		SubmitterName:   req.SubmitterName,
		QrcodeFilePath:  qrRelPath,
		QrcodeFileName:  qrOrigName,
		QrcodeFileExt:   qrExt,
		QrcodeFileSize:  qrSize,
		Qrcode2FilePath: qr2RelPath,
		Qrcode2FileName: qr2OrigName,
		Qrcode2FileExt:  qr2Ext,
		Qrcode2FileSize: qr2Size,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := i.db.WithContext(ctx).Create(ins).Error; err != nil {
		if qrRelPath != "" {
			i.safeRemoveFile(qrRelPath)
		}
		if qr2RelPath != "" {
			i.safeRemoveFile(qr2RelPath)
		}
		return nil, err
	}
	ins.FillDerivedFields()
	return ins, nil
}

func (i *RefundImpl) UpdateRefund(ctx context.Context, req *refund.UpdateRefundRequest) (*refund.Refund, error) {
	var existing refund.Refund
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("退款记录不存在")
		}
		return nil, err
	}

	isPrivileged := req.IsSuperAdmin || req.CanProcess
	if !isPrivileged && !req.CanViewAll && existing.SubmitterID != req.OperatorID {
		return nil, errors.New("无权编辑他人的退款申请")
	}
	if !isPrivileged && existing.Status == refund.StatusRefunded {
		return nil, errors.New("该退款已完成，无法修改；如需更正请联系财务处理")
	}

	articleInfo := strings.TrimSpace(req.ArticleInfo)
	if articleInfo == "" {
		return nil, errors.New("文章信息不能为空")
	}
	if req.RefundAmount <= 0 {
		return nil, errors.New("退款金额必须大于 0")
	}

	account := strings.TrimSpace(req.RefundAccount)
	willHaveQr1 := (existing.QrcodeFilePath != "" && !req.RemoveQrcode) || req.QrcodeFile != nil
	willHaveQr2 := (existing.Qrcode2FilePath != "" && !req.RemoveQrcode2) || req.QrcodeFile2 != nil
	if account == "" && !willHaveQr1 && !willHaveQr2 {
		return nil, errors.New("请填写退款账号或保留/上传收款码图片（至少提供一项）")
	}

	now := time.Now().Unix()
	updates := map[string]interface{}{
		"article_info":   articleInfo,
		"refund_amount":  roundMoney(req.RefundAmount),
		"refund_channel": normalizeChannel(req.RefundChannel),
		"payee_name":     strings.TrimSpace(req.PayeeName),
		"refund_account": account,
		"refund_reason":  strings.TrimSpace(req.RefundReason),
		"remark":         strings.TrimSpace(req.Remark),
		"updated_at":     now,
	}

	oldQrPath := existing.QrcodeFilePath
	oldQr2Path := existing.Qrcode2FilePath
	var newQrPath, newQr2Path string
	if req.QrcodeFile != nil {
		rel, ext, err := i.saveUploadedFile(fmt.Sprintf("qr1_%d", existing.ID), req.QrcodeFile, allowedQrcodeExts)
		if err != nil {
			return nil, fmt.Errorf("收款码1上传失败: %w", err)
		}
		newQrPath = rel
		updates["qrcode_file_path"] = rel
		updates["qrcode_file_name"] = req.QrcodeFile.OrigName
		updates["qrcode_file_ext"] = ext
		updates["qrcode_file_size"] = req.QrcodeFile.Size
		existing.QrcodeFilePath = rel
		existing.QrcodeFileName = req.QrcodeFile.OrigName
		existing.QrcodeFileExt = ext
		existing.QrcodeFileSize = req.QrcodeFile.Size
	} else if req.RemoveQrcode {
		updates["qrcode_file_path"] = ""
		updates["qrcode_file_name"] = ""
		updates["qrcode_file_ext"] = ""
		updates["qrcode_file_size"] = 0
		existing.QrcodeFilePath = ""
		existing.QrcodeFileName = ""
		existing.QrcodeFileExt = ""
		existing.QrcodeFileSize = 0
	}

	if req.QrcodeFile2 != nil {
		rel, ext, err := i.saveUploadedFile(fmt.Sprintf("qr2_%d", existing.ID), req.QrcodeFile2, allowedQrcodeExts)
		if err != nil {
			if newQrPath != "" {
				i.safeRemoveFile(newQrPath)
			}
			return nil, fmt.Errorf("收款码2上传失败: %w", err)
		}
		newQr2Path = rel
		updates["qrcode2_file_path"] = rel
		updates["qrcode2_file_name"] = req.QrcodeFile2.OrigName
		updates["qrcode2_file_ext"] = ext
		updates["qrcode2_file_size"] = req.QrcodeFile2.Size
		existing.Qrcode2FilePath = rel
		existing.Qrcode2FileName = req.QrcodeFile2.OrigName
		existing.Qrcode2FileExt = ext
		existing.Qrcode2FileSize = req.QrcodeFile2.Size
	} else if req.RemoveQrcode2 {
		updates["qrcode2_file_path"] = ""
		updates["qrcode2_file_name"] = ""
		updates["qrcode2_file_ext"] = ""
		updates["qrcode2_file_size"] = 0
		existing.Qrcode2FilePath = ""
		existing.Qrcode2FileName = ""
		existing.Qrcode2FileExt = ""
		existing.Qrcode2FileSize = 0
	}

	// 驳回态重新编辑保存后自动恢复为「待退款」并清空驳回原因
	if existing.Status == refund.StatusRejected {
		updates["status"] = refund.StatusPending
		updates["reject_reason"] = ""
		existing.Status = refund.StatusPending
		existing.RejectReason = ""
	}

	if err := i.db.WithContext(ctx).Model(&refund.Refund{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		if newQrPath != "" {
			i.safeRemoveFile(newQrPath)
		}
		if newQr2Path != "" {
			i.safeRemoveFile(newQr2Path)
		}
		return nil, err
	}

	if oldQrPath != "" && (newQrPath != "" || req.RemoveQrcode) && oldQrPath != newQrPath {
		i.safeRemoveFile(oldQrPath)
	}
	if oldQr2Path != "" && (newQr2Path != "" || req.RemoveQrcode2) && oldQr2Path != newQr2Path {
		i.safeRemoveFile(oldQr2Path)
	}

	existing.ArticleInfo = articleInfo
	existing.RefundAmount = roundMoney(req.RefundAmount)
	existing.RefundChannel = normalizeChannel(req.RefundChannel)
	existing.PayeeName = strings.TrimSpace(req.PayeeName)
	existing.RefundAccount = account
	existing.RefundReason = strings.TrimSpace(req.RefundReason)
	existing.Remark = strings.TrimSpace(req.Remark)
	existing.UpdatedAt = now
	existing.FillDerivedFields()
	return &existing, nil
}

func (i *RefundImpl) UploadVoucher(ctx context.Context, req *refund.UploadVoucherRequest) (*refund.Refund, error) {
	if req.ID <= 0 {
		return nil, errors.New("无效的退款记录ID")
	}
	if req.File == nil {
		return nil, errors.New("请上传退款打款凭证（图片或 PDF）")
	}

	var existing refund.Refund
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("退款记录不存在")
		}
		return nil, err
	}

	rel, ext, err := i.saveUploadedFile(fmt.Sprintf("voucher_%d", existing.ID), req.File, allowedVoucherExts)
	if err != nil {
		return nil, fmt.Errorf("打款凭证上传失败: %w", err)
	}

	oldVoucherPath := existing.VoucherFilePath
	now := time.Now().Unix()
	refundedAt := req.RefundedAt
	if refundedAt <= 0 {
		refundedAt = now
	}

	updates := map[string]interface{}{
		"status":            refund.StatusRefunded,
		"reject_reason":     "",
		"processor_id":      req.ProcessorID,
		"processor_name":    req.ProcessorName,
		"refunded_at":       refundedAt,
		"voucher_file_path": rel,
		"voucher_file_name": req.File.OrigName,
		"voucher_file_ext":  ext,
		"voucher_file_size": req.File.Size,
		"updated_at":        now,
	}
	if req.Remark != nil {
		updates["remark"] = strings.TrimSpace(*req.Remark)
		existing.Remark = strings.TrimSpace(*req.Remark)
	}

	if err := i.db.WithContext(ctx).Model(&refund.Refund{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		i.safeRemoveFile(rel)
		return nil, err
	}

	if oldVoucherPath != "" && oldVoucherPath != rel {
		i.safeRemoveFile(oldVoucherPath)
	}

	existing.Status = refund.StatusRefunded
	existing.RejectReason = ""
	existing.ProcessorID = req.ProcessorID
	existing.ProcessorName = req.ProcessorName
	existing.RefundedAt = refundedAt
	existing.VoucherFilePath = rel
	existing.VoucherFileName = req.File.OrigName
	existing.VoucherFileExt = ext
	existing.VoucherFileSize = req.File.Size
	existing.UpdatedAt = now
	existing.FillDerivedFields()
	return &existing, nil
}

func (i *RefundImpl) RejectRefund(ctx context.Context, req *refund.RejectRefundRequest) (*refund.Refund, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, errors.New("请填写驳回原因")
	}

	var existing refund.Refund
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("退款记录不存在")
		}
		return nil, err
	}
	if existing.Status == refund.StatusRefunded {
		return nil, errors.New("该退款已完成，不能驳回")
	}

	now := time.Now().Unix()
	updates := map[string]interface{}{
		"status":         refund.StatusRejected,
		"reject_reason":  reason,
		"processor_id":   req.ProcessorID,
		"processor_name": req.ProcessorName,
		"updated_at":     now,
	}
	if err := i.db.WithContext(ctx).Model(&refund.Refund{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	existing.Status = refund.StatusRejected
	existing.RejectReason = reason
	existing.ProcessorID = req.ProcessorID
	existing.ProcessorName = req.ProcessorName
	existing.UpdatedAt = now
	existing.FillDerivedFields()
	return &existing, nil
}

func (i *RefundImpl) DeleteRefund(ctx context.Context, req *refund.DeleteRefundRequest) error {
	var existing refund.Refund
	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("退款记录不存在")
		}
		return err
	}

	isPrivileged := req.IsSuperAdmin || req.CanProcess
	if !isPrivileged && !req.CanViewAll && existing.SubmitterID != req.OperatorID {
		return errors.New("无权删除他人的退款申请")
	}
	if !isPrivileged && existing.Status == refund.StatusRefunded {
		return errors.New("该退款已完成，无法删除")
	}

	if err := i.db.WithContext(ctx).Where("id = ?", req.ID).Delete(&refund.Refund{}).Error; err != nil {
		return err
	}
	if existing.QrcodeFilePath != "" {
		i.safeRemoveFile(existing.QrcodeFilePath)
	}
	if existing.Qrcode2FilePath != "" {
		i.safeRemoveFile(existing.Qrcode2FilePath)
	}
	if existing.VoucherFilePath != "" {
		i.safeRemoveFile(existing.VoucherFilePath)
	}
	return nil
}

func (i *RefundImpl) GetRefundFile(ctx context.Context, id int64, kind string, operatorID int64, canViewAll bool) (*refund.GetRefundFileResult, error) {
	ins, err := i.GetRefund(ctx, id, operatorID, canViewAll)
	if err != nil {
		return nil, err
	}

	var relPath, fileName, fileExt string
	normKind := strings.ToLower(strings.TrimSpace(kind))
	switch normKind {
	case "qrcode":
		if ins.QrcodeFilePath != "" {
			relPath = ins.QrcodeFilePath
			fileName = ins.QrcodeFileName
			fileExt = ins.QrcodeFileExt
		} else if ins.Qrcode2FilePath != "" {
			relPath = ins.Qrcode2FilePath
			fileName = ins.Qrcode2FileName
			fileExt = ins.Qrcode2FileExt
		}
	case "qrcode2":
		relPath = ins.Qrcode2FilePath
		fileName = ins.Qrcode2FileName
		fileExt = ins.Qrcode2FileExt
	case "voucher":
		relPath = ins.VoucherFilePath
		fileName = ins.VoucherFileName
		fileExt = ins.VoucherFileExt
	default:
		return nil, errors.New("无效的附件类型")
	}

	if relPath == "" {
		return nil, errors.New("尚未上传该附件文件")
	}

	absPath, err := i.resolveSafePath(relPath)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(absPath); err != nil {
		return nil, errors.New("附件文件不存在或已被移除")
	}

	return &refund.GetRefundFileResult{
		AbsPath:      absPath,
		FileName:     fileName,
		FileExt:      fileExt,
		ArticleInfo:  ins.ArticleInfo,
		RefundAmount: ins.RefundAmount,
		Kind:         strings.ToLower(strings.TrimSpace(kind)),
	}, nil
}

func (i *RefundImpl) resolveSafePath(relPath string) (string, error) {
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

func (i *RefundImpl) safeRemoveFile(relPath string) {
	absPath, err := i.resolveSafePath(relPath)
	if err != nil {
		return
	}
	_ = os.Remove(absPath)
}
