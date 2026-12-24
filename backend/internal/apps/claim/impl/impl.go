package impl

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"math"
	"periodical/conf"
	"periodical/internal/apps/claim"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ClaimImpl struct {
	db *gorm.DB
}

func NewClaimImpl() *ClaimImpl {
	impl := &ClaimImpl{
		db: conf.C().MySQL.GetConn().Debug(),
	}
	impl.ensureSchema()
	return impl
}

func (s *ClaimImpl) ensureSchema() {
	ddl := `CREATE TABLE IF NOT EXISTS claims (
		id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
		record_type varchar(20) NOT NULL DEFAULT 'claim' COMMENT '类型：claim-领款, transfer-转刊, withdraw-撤稿',
		root_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '原始领款单ID（串联订单链路）',
		parent_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '上一笔关联单据ID',
		article_info varchar(500) NOT NULL COMMENT '文章信息',
		biz_date varchar(10) NOT NULL DEFAULT '' COMMENT '业务发生日期 YYYY-MM-DD',
		biz_month varchar(7) NOT NULL DEFAULT '' COMMENT '归属核算月份 YYYY-MM',
		deal_price decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '成交价（转刊为新成交价，撤稿为原成交价）',
		cost decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '成本（转刊为新成本，撤稿为最终不可退成本）',
		refund_amount decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '退还客户金额（撤稿/高转低退差）',
		extra_loss decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '原刊不可退损耗（转刊附加成本）',
		orig_deal_price decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '关联原单累计成交价快照',
		orig_cost decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '关联原单累计成本快照',
		orig_profit decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '关联原单累计已记利润快照',
		orig_biz_month varchar(7) NOT NULL DEFAULT '' COMMENT '关联原单归属月份',
		deal_delta decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '计入本月成交净变动',
		cost_delta decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '计入本月成本净变动',
		profit decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '计入本月利润净变动',
		is_manual_profit tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否人工微调利润：0-否，1-是',
		latest_status varchar(20) NOT NULL DEFAULT 'normal' COMMENT '链路最新状态：normal/transferred/withdrawn',
		confirm_status tinyint(1) NOT NULL DEFAULT 0 COMMENT '财务核对状态：0-待核对，1-已确认锁定',
		remark text COMMENT '备注说明',
		submitter_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '登记人/业务员ID',
		submitter_name varchar(64) NOT NULL DEFAULT '' COMMENT '登记人/业务员姓名',
		confirmer_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '财务核对人ID',
		confirmer_name varchar(64) NOT NULL DEFAULT '' COMMENT '财务核对人姓名',
		confirmed_at bigint NOT NULL DEFAULT 0 COMMENT '核对确认时间戳',
		created_at bigint NOT NULL DEFAULT 0 COMMENT '创建时间戳',
		updated_at bigint NOT NULL DEFAULT 0 COMMENT '更新时间戳',
		PRIMARY KEY (id),
		KEY idx_claims_biz_month (biz_month),
		KEY idx_claims_record_type (record_type),
		KEY idx_claims_root_id (root_id),
		KEY idx_claims_parent_id (parent_id),
		KEY idx_claims_submitter_id (submitter_id),
		KEY idx_claims_confirm_status (confirm_status)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='领款管理月度流水表';`
	if err := s.db.Exec(ddl).Error; err != nil {
		log.Printf("初始化领款管理表失败: %v", err)
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func normalizeBizDateAndMonth(raw string) (string, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		now := time.Now()
		return now.Format("2006-01-02"), now.Format("2006-01"), nil
	}
	t, err := time.ParseInLocation("2006-01-02", trimmed, time.Local)
	if err != nil {
		return "", "", errors.New("业务日期格式无效，应为 YYYY-MM-DD")
	}
	return t.Format("2006-01-02"), t.Format("2006-01"), nil
}

func currentBizMonth() string {
	return time.Now().Format("2006-01")
}

func validateRecordType(rt string) error {
	switch rt {
	case claim.TypeClaim, claim.TypeTransfer, claim.TypeWithdraw:
		return nil
	default:
		return errors.New("无效的业务类型，仅支持领款、转刊、撤稿")
	}
}

func recordTypeLabel(rt string) string {
	switch rt {
	case claim.TypeClaim:
		return "领款"
	case claim.TypeTransfer:
		return "转刊"
	case claim.TypeWithdraw:
		return "撤稿"
	default:
		return rt
	}
}

type chainTotals struct {
	DealTotal   float64
	CostTotal   float64
	ProfitTotal float64
}

func (s *ClaimImpl) getChainTotals(tx *gorm.DB, rootID int64, excludeID int64) (chainTotals, error) {
	var agg struct {
		DealTotal   float64 `gorm:"column:deal_total"`
		CostTotal   float64 `gorm:"column:cost_total"`
		ProfitTotal float64 `gorm:"column:profit_total"`
	}
	q := tx.Model(&claim.Claim{}).
		Select("COALESCE(SUM(deal_delta), 0) AS deal_total, COALESCE(SUM(cost_delta), 0) AS cost_total, COALESCE(SUM(profit), 0) AS profit_total").
		Where("root_id = ?", rootID)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Scan(&agg).Error; err != nil {
		return chainTotals{}, err
	}
	return chainTotals{
		DealTotal:   round2(agg.DealTotal),
		CostTotal:   round2(agg.CostTotal),
		ProfitTotal: round2(agg.ProfitTotal),
	}, nil
}

func (s *ClaimImpl) hasChildren(tx *gorm.DB, id int64) (bool, error) {
	var cnt int64
	if err := tx.Model(&claim.Claim{}).Where("parent_id = ?", id).Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (s *ClaimImpl) markHasChildren(ctx context.Context, items []*claim.Claim) {
	if len(items) == 0 {
		return
	}
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	var parentIDs []int64
	_ = s.db.WithContext(ctx).Model(&claim.Claim{}).
		Distinct("parent_id").
		Where("parent_id IN ?", ids).
		Pluck("parent_id", &parentIDs).Error
	hasMap := make(map[int64]bool, len(parentIDs))
	for _, pid := range parentIDs {
		hasMap[pid] = true
	}
	for _, it := range items {
		it.HasChildren = hasMap[it.ID]
	}
}

func (s *ClaimImpl) syncChainLatestStatus(tx *gorm.DB, rootID int64) error {
	if rootID <= 0 {
		return nil
	}
	var chain []*claim.Claim
	if err := tx.Where("root_id = ?", rootID).Order("id ASC").Find(&chain).Error; err != nil {
		return err
	}
	if len(chain) == 0 {
		return nil
	}
	last := chain[len(chain)-1]
	targetStatus := claim.LatestNormal
	switch last.RecordType {
	case claim.TypeTransfer:
		targetStatus = claim.LatestTransferred
	case claim.TypeWithdraw:
		targetStatus = claim.LatestWithdrawn
	default:
		targetStatus = claim.LatestNormal
	}
	// 非最后一条节点均标注最新链路状态；最后一条若为撤稿则标 withdrawn，否则标 normal
	for idx, node := range chain {
		st := targetStatus
		if idx == len(chain)-1 && node.RecordType != claim.TypeWithdraw {
			st = claim.LatestNormal
		}
		if node.LatestStatus != st {
			if err := tx.Model(&claim.Claim{}).Where("id = ?", node.ID).Update("latest_status", st).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *ClaimImpl) buildListBaseQuery(ctx context.Context, req *claim.QueryClaimRequest) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&claim.Claim{})
	if !req.CanViewAll {
		q = q.Where("submitter_id = ?", req.CurrentUserID)
	} else if sub := strings.TrimSpace(req.SubmitterName); sub != "" {
		q = q.Where("submitter_name LIKE ?", "%"+sub+"%")
	}
	if m := strings.TrimSpace(req.BizMonth); m != "" {
		q = q.Where("biz_month = ?", m)
	}
	if rt := strings.TrimSpace(req.RecordType); rt != "" {
		q = q.Where("record_type = ?", rt)
	}
	if req.ConfirmStatus != nil {
		q = q.Where("confirm_status = ?", *req.ConfirmStatus)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(article_info LIKE ? OR remark LIKE ?)", like, like)
	}
	return q
}

func (s *ClaimImpl) calcSummary(ctx context.Context, req *claim.QueryClaimRequest) (claim.ClaimSummary, error) {
	// 汇总卡片以所选核算月份 + 权限/业务员维度为准，不受类型/关键字/核对状态局部筛选干扰，便于直观核对整月账目
	q := s.db.WithContext(ctx).Model(&claim.Claim{})
	if !req.CanViewAll {
		q = q.Where("submitter_id = ?", req.CurrentUserID)
	} else if sub := strings.TrimSpace(req.SubmitterName); sub != "" {
		q = q.Where("submitter_name LIKE ?", "%"+sub+"%")
	}
	bizMonth := strings.TrimSpace(req.BizMonth)
	if bizMonth != "" {
		q = q.Where("biz_month = ?", bizMonth)
	}

	var agg struct {
		TotalCount          int64   `gorm:"column:total_count"`
		ClaimCount          int64   `gorm:"column:claim_count"`
		TransferCount       int64   `gorm:"column:transfer_count"`
		WithdrawCount       int64   `gorm:"column:withdraw_count"`
		NetDealAmount       float64 `gorm:"column:net_deal_amount"`
		NetCostAmount       float64 `gorm:"column:net_cost_amount"`
		NetProfitAmount     float64 `gorm:"column:net_profit_amount"`
		PendingConfirmCount int64   `gorm:"column:pending_confirm_count"`
		ConfirmedCount      int64   `gorm:"column:confirmed_count"`
	}
	err := q.Select(`
		COUNT(*) AS total_count,
		SUM(CASE WHEN record_type = 'claim' THEN 1 ELSE 0 END) AS claim_count,
		SUM(CASE WHEN record_type = 'transfer' THEN 1 ELSE 0 END) AS transfer_count,
		SUM(CASE WHEN record_type = 'withdraw' THEN 1 ELSE 0 END) AS withdraw_count,
		COALESCE(SUM(deal_delta), 0) AS net_deal_amount,
		COALESCE(SUM(cost_delta), 0) AS net_cost_amount,
		COALESCE(SUM(profit), 0) AS net_profit_amount,
		SUM(CASE WHEN confirm_status = 0 THEN 1 ELSE 0 END) AS pending_confirm_count,
		SUM(CASE WHEN confirm_status = 1 THEN 1 ELSE 0 END) AS confirmed_count
	`).Scan(&agg).Error
	if err != nil {
		return claim.ClaimSummary{}, err
	}
	return claim.ClaimSummary{
		BizMonth:            bizMonth,
		TotalCount:          agg.TotalCount,
		ClaimCount:          agg.ClaimCount,
		TransferCount:       agg.TransferCount,
		WithdrawCount:       agg.WithdrawCount,
		NetDealAmount:       round2(agg.NetDealAmount),
		NetCostAmount:       round2(agg.NetCostAmount),
		NetProfitAmount:     round2(agg.NetProfitAmount),
		PendingConfirmCount: agg.PendingConfirmCount,
		ConfirmedCount:      agg.ConfirmedCount,
	}, nil
}

func (s *ClaimImpl) QueryClaims(ctx context.Context, req *claim.QueryClaimRequest) (*claim.QueryClaimResponse, error) {
	baseQ := s.buildListBaseQuery(ctx, req)

	var total int64
	if err := baseQ.Count(&total).Error; err != nil {
		return nil, err
	}

	items := make([]*claim.Claim, 0)
	if err := baseQ.Order("biz_date DESC, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	s.markHasChildren(ctx, items)

	summary, err := s.calcSummary(ctx, req)
	if err != nil {
		return nil, err
	}

	return &claim.QueryClaimResponse{
		Total:   total,
		Items:   items,
		Summary: summary,
	}, nil
}

func (s *ClaimImpl) GetClaimDetail(ctx context.Context, id int64, currentUserID int64, canViewAll bool) (*claim.ClaimDetailResponse, error) {
	ins := &claim.Claim{}
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(ins).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("领款记录不存在")
		}
		return nil, err
	}
	if !canViewAll && ins.SubmitterID != currentUserID {
		return nil, errors.New("无权查看他人的领款记录")
	}
	hasChild, _ := s.hasChildren(s.db.WithContext(ctx), ins.ID)
	ins.HasChildren = hasChild

	chain := make([]*claim.Claim, 0)
	if ins.RootID > 0 {
		if err := s.db.WithContext(ctx).Where("root_id = ?", ins.RootID).Order("id ASC").Find(&chain).Error; err != nil {
			return nil, err
		}
	} else {
		chain = append(chain, ins)
	}

	var dealSum, costSum, profitSum float64
	for _, node := range chain {
		dealSum += node.DealDelta
		costSum += node.CostDelta
		profitSum += node.Profit
	}

	return &claim.ClaimDetailResponse{
		Item:             ins,
		Chain:            chain,
		ChainDealTotal:   round2(dealSum),
		ChainCostTotal:   round2(costSum),
		ChainProfitTotal: round2(profitSum),
	}, nil
}

// ListLinkOptions 获取可关联发起转刊/撤稿的原单选项（每个有效订单链仅返回最新末端节点，且排除已撤稿链路）
func (s *ClaimImpl) ListLinkOptions(ctx context.Context, keyword string, currentUserID int64, canViewAll bool) ([]*claim.LinkOption, error) {
	q := s.db.WithContext(ctx).Model(&claim.Claim{}).
		Where("record_type IN (?, ?)", claim.TypeClaim, claim.TypeTransfer).
		Where("latest_status = ?", claim.LatestNormal)
	if !canViewAll {
		q = q.Where("submitter_id = ?", currentUserID)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		q = q.Where("article_info LIKE ?", "%"+kw+"%")
	}

	var rows []*claim.Claim
	if err := q.Order("biz_date DESC, id DESC").Limit(50).Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]*claim.LinkOption, 0, len(rows))
	for _, r := range rows {
		rootID := r.RootID
		if rootID <= 0 {
			rootID = r.ID
		}
		totals, err := s.getChainTotals(s.db.WithContext(ctx), rootID, 0)
		if err != nil {
			continue
		}
		result = append(result, &claim.LinkOption{
			ID:               r.ID,
			RootID:           rootID,
			RecordType:       r.RecordType,
			ArticleInfo:      r.ArticleInfo,
			BizDate:          r.BizDate,
			BizMonth:         r.BizMonth,
			SubmitterName:    r.SubmitterName,
			ChainDealTotal:   totals.DealTotal,
			ChainCostTotal:   totals.CostTotal,
			ChainProfitTotal: totals.ProfitTotal,
		})
	}
	return result, nil
}

func (s *ClaimImpl) ListSubmitterStats(ctx context.Context, bizMonth string, currentUserID int64, canViewAll bool) ([]*claim.SubmitterStat, error) {
	q := s.db.WithContext(ctx).Model(&claim.Claim{})
	if !canViewAll {
		q = q.Where("submitter_id = ?", currentUserID)
	}
	if m := strings.TrimSpace(bizMonth); m != "" {
		q = q.Where("biz_month = ?", m)
	}

	stats := make([]*claim.SubmitterStat, 0)
	err := q.Select(`
		submitter_id,
		submitter_name,
		COUNT(*) AS total_count,
		SUM(CASE WHEN record_type = 'claim' THEN 1 ELSE 0 END) AS claim_count,
		SUM(CASE WHEN record_type = 'transfer' THEN 1 ELSE 0 END) AS transfer_count,
		SUM(CASE WHEN record_type = 'withdraw' THEN 1 ELSE 0 END) AS withdraw_count,
		COALESCE(SUM(deal_delta), 0) AS net_deal_amount,
		COALESCE(SUM(cost_delta), 0) AS net_cost_amount,
		COALESCE(SUM(profit), 0) AS net_profit_amount,
		SUM(CASE WHEN confirm_status = 1 THEN 1 ELSE 0 END) AS confirmed_count
	`).Group("submitter_id, submitter_name").Order("net_profit_amount DESC, total_count DESC").Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	for _, st := range stats {
		st.NetDealAmount = round2(st.NetDealAmount)
		st.NetCostAmount = round2(st.NetCostAmount)
		st.NetProfitAmount = round2(st.NetProfitAmount)
	}
	return stats, nil
}

// computeLedgerFields 根据业务类型和口径 A 计算净变动字段（deal_delta, cost_delta, profit）
func computeLedgerFields(
	rec *claim.Claim,
	origDeal, origCost, origProfit float64,
	isManual bool,
	manualProfit float64,
) error {
	switch rec.RecordType {
	case claim.TypeClaim:
		if rec.DealPrice < 0 || rec.Cost < 0 {
			return errors.New("成交价与成本不能为负数")
		}
		rec.DealPrice = round2(rec.DealPrice)
		rec.Cost = round2(rec.Cost)
		rec.RefundAmount = 0
		rec.ExtraLoss = 0
		rec.OrigDealPrice = 0
		rec.OrigCost = 0
		rec.OrigProfit = 0
		rec.DealDelta = rec.DealPrice
		rec.CostDelta = rec.Cost
		rec.Profit = round2(rec.DealPrice - rec.Cost)

	case claim.TypeTransfer:
		if rec.DealPrice < 0 || rec.Cost < 0 || rec.ExtraLoss < 0 {
			return errors.New("新成交价、新成本与原刊损耗不能为负数")
		}
		rec.DealPrice = round2(rec.DealPrice)
		rec.Cost = round2(rec.Cost)
		rec.ExtraLoss = round2(rec.ExtraLoss)
		rec.OrigDealPrice = round2(origDeal)
		rec.OrigCost = round2(origCost)
		rec.OrigProfit = round2(origProfit)

		// 若高转低，记录退还客户差价方便展示；低转高时为 0
		if origDeal > rec.DealPrice {
			rec.RefundAmount = round2(origDeal - rec.DealPrice)
		} else {
			rec.RefundAmount = 0
		}

		// 严格差额记账法：本月成交变动 = 新成交 - 历史累计成交；本月成本变动 = (新成本 + 原刊损耗) - 历史累计成本
		rec.DealDelta = round2(rec.DealPrice - origDeal)
		rec.CostDelta = round2((rec.Cost + rec.ExtraLoss) - origCost)
		newTotalProfit := round2(rec.DealPrice - rec.Cost - rec.ExtraLoss)
		rec.Profit = round2(newTotalProfit - origProfit)

	case claim.TypeWithdraw:
		if rec.RefundAmount < 0 || rec.Cost < 0 {
			return errors.New("退还客户金额与不可退成本不能为负数")
		}
		rec.DealPrice = round2(origDeal)
		rec.Cost = round2(rec.Cost)
		rec.RefundAmount = round2(rec.RefundAmount)
		rec.ExtraLoss = 0
		rec.OrigDealPrice = round2(origDeal)
		rec.OrigCost = round2(origCost)
		rec.OrigProfit = round2(origProfit)

		// 口径 A（严格财务净损益）：
		// 订单终局保留成交额 = 原累计成交 - 退还客户金额  => 本月成交净变动 = -退还客户金额
		// 订单终局实际成本   = 不可退成本(cost)          => 本月成本净变动 = 不可退成本 - 原累计成本
		// 订单终局真实利润   = (原累计成交 - 退还客户金额) - 不可退成本
		// 本月计入利润冲减   = 订单终局真实利润 - 历史已记利润（严格满足 deal_delta - cost_delta = profit）
		rec.DealDelta = round2(-rec.RefundAmount)
		rec.CostDelta = round2(rec.Cost - origCost)
		finalProfit := round2((origDeal - rec.RefundAmount) - rec.Cost)
		rec.Profit = round2(finalProfit - origProfit)
	}

	if isManual {
		rec.IsManualProfit = 1
		rec.Profit = round2(manualProfit)
	} else {
		rec.IsManualProfit = 0
	}
	return nil
}

func (s *ClaimImpl) CreateClaim(ctx context.Context, req *claim.CreateClaimRequest) (*claim.Claim, error) {
	req.RecordType = strings.TrimSpace(req.RecordType)
	if req.RecordType == "" {
		req.RecordType = claim.TypeClaim
	}
	if err := validateRecordType(req.RecordType); err != nil {
		return nil, err
	}
	articleInfo := strings.TrimSpace(req.ArticleInfo)
	if articleInfo == "" {
		return nil, errors.New("请填写文章信息")
	}
	bizDate, bizMonth, err := normalizeBizDateAndMonth(req.BizDate)
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	var created *claim.Claim

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rec := &claim.Claim{
			RecordType:    req.RecordType,
			ArticleInfo:   articleInfo,
			BizDate:       bizDate,
			BizMonth:      bizMonth,
			DealPrice:     req.DealPrice,
			Cost:          req.Cost,
			RefundAmount:  req.RefundAmount,
			ExtraLoss:     req.ExtraLoss,
			LatestStatus:  claim.LatestNormal,
			ConfirmStatus: claim.ConfirmPending,
			Remark:        strings.TrimSpace(req.Remark),
			SubmitterID:   req.SubmitterID,
			SubmitterName: req.SubmitterName,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		var origDeal, origCost, origProfit float64
		if req.RecordType == claim.TypeClaim {
			rec.ParentID = 0
			rec.RootID = 0
		} else if req.ParentID > 0 {
			// 关联系统内原单
			parent := &claim.Claim{}
			if err := tx.Where("id = ?", req.ParentID).First(parent).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("关联的原领款记录不存在")
				}
				return err
			}
			if !req.CanViewAll && parent.SubmitterID != req.SubmitterID {
				return errors.New("只能对自己名下的领款记录发起转刊或撤稿")
			}
			if parent.RecordType == claim.TypeWithdraw || parent.LatestStatus == claim.LatestWithdrawn {
				return errors.New("该文章已撤稿，不能重复发起转刊或撤稿")
			}
			// 防止对非末端节点重复分支（确保订单链线性清晰）
			hasChild, err := s.hasChildren(tx, parent.ID)
			if err != nil {
				return err
			}
			if hasChild {
				return errors.New("该记录已有后续转刊/撤稿流水，请在最新一条记录上继续操作")
			}

			rootID := parent.RootID
			if rootID <= 0 {
				rootID = parent.ID
			}
			totals, err := s.getChainTotals(tx, rootID, 0)
			if err != nil {
				return err
			}
			origDeal = totals.DealTotal
			origCost = totals.CostTotal
			origProfit = totals.ProfitTotal

			rec.ParentID = parent.ID
			rec.RootID = rootID
			rec.OrigBizMonth = parent.BizMonth
			// 保持与原单一致的归属业务员，避免财务代操作转刊/撤稿时把冲减算到财务个人名下
			rec.SubmitterID = parent.SubmitterID
			rec.SubmitterName = parent.SubmitterName
		} else {
			// 独立补录旧 Excel 历史单的转刊/撤稿
			if req.OrigDealPrice < 0 || req.OrigCost < 0 {
				return errors.New("原单成交价与原单成本不能为负数")
			}
			origDeal = round2(req.OrigDealPrice)
			origCost = round2(req.OrigCost)
			origProfit = round2(origDeal - origCost)
			rec.ParentID = 0
			rec.RootID = 0
			rec.OrigBizMonth = strings.TrimSpace(req.OrigBizMonth)
		}

		if err := computeLedgerFields(rec, origDeal, origCost, origProfit, req.IsManualProfit, req.ManualProfit); err != nil {
			return err
		}
		if rec.RecordType == claim.TypeWithdraw {
			rec.LatestStatus = claim.LatestWithdrawn
		}

		if err := tx.Create(rec).Error; err != nil {
			return err
		}

		// 新领款或独立补录单将 root_id 回写为自身 ID，便于统一按 root_id 查链路
		if rec.RootID == 0 {
			rec.RootID = rec.ID
			if err := tx.Model(rec).Update("root_id", rec.ID).Error; err != nil {
				return err
			}
		} else {
			if err := s.syncChainLatestStatus(tx, rec.RootID); err != nil {
				return err
			}
		}

		created = rec
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *ClaimImpl) UpdateClaim(ctx context.Context, req *claim.UpdateClaimRequest) (*claim.Claim, error) {
	articleInfo := strings.TrimSpace(req.ArticleInfo)
	if articleInfo == "" {
		return nil, errors.New("请填写文章信息")
	}
	bizDate, bizMonth, err := normalizeBizDateAndMonth(req.BizDate)
	if err != nil {
		return nil, err
	}

	var updated *claim.Claim
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ins := &claim.Claim{}
		if err := tx.Where("id = ?", req.ID).First(ins).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("领款记录不存在")
			}
			return err
		}

		isAdmin := req.CanConfirm || req.IsSuperAdmin
		if !isAdmin && !req.CanViewAll && ins.SubmitterID != req.OperatorID {
			return errors.New("只能编辑本人登记的领款记录")
		}
		if ins.ConfirmStatus == claim.ConfirmLocked {
			return errors.New("该记录已经财务核对锁定，如需修改请先由财务取消锁定")
		}
		if !isAdmin && ins.BizMonth != currentBizMonth() {
			return errors.New("历史月份的记录已封账不可修改，如发生变动请新增转刊或撤稿记录")
		}

		hasChild, err := s.hasChildren(tx, ins.ID)
		if err != nil {
			return err
		}
		if hasChild {
			return errors.New("该记录已有后续转刊或撤稿流水，为确保账目守恒不可直接修改原单金额，请先处理下游记录")
		}

		ins.ArticleInfo = articleInfo
		ins.BizDate = bizDate
		ins.BizMonth = bizMonth
		ins.DealPrice = req.DealPrice
		ins.Cost = req.Cost
		ins.RefundAmount = req.RefundAmount
		ins.ExtraLoss = req.ExtraLoss
		ins.Remark = strings.TrimSpace(req.Remark)
		ins.UpdatedAt = time.Now().Unix()

		var origDeal, origCost, origProfit float64
		if ins.RecordType != claim.TypeClaim {
			if ins.ParentID > 0 {
				totals, err := s.getChainTotals(tx, ins.RootID, ins.ID)
				if err != nil {
					return err
				}
				origDeal = totals.DealTotal
				origCost = totals.CostTotal
				origProfit = totals.ProfitTotal
			} else {
				if req.OrigDealPrice < 0 || req.OrigCost < 0 {
					return errors.New("原单成交价与原单成本不能为负数")
				}
				origDeal = round2(req.OrigDealPrice)
				origCost = round2(req.OrigCost)
				origProfit = round2(origDeal - origCost)
				ins.OrigBizMonth = strings.TrimSpace(req.OrigBizMonth)
			}
		}

		if err := computeLedgerFields(ins, origDeal, origCost, origProfit, req.IsManualProfit, req.ManualProfit); err != nil {
			return err
		}

		if err := tx.Save(ins).Error; err != nil {
			return err
		}
		updated = ins
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *ClaimImpl) ConfirmClaim(ctx context.Context, req *claim.ConfirmClaimRequest) (*claim.Claim, error) {
	if req.ConfirmStatus != claim.ConfirmPending && req.ConfirmStatus != claim.ConfirmLocked {
		return nil, errors.New("无效的核对状态")
	}
	ins := &claim.Claim{}
	if err := s.db.WithContext(ctx).Where("id = ?", req.ID).First(ins).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("领款记录不存在")
		}
		return nil, err
	}

	now := time.Now().Unix()
	ins.ConfirmStatus = req.ConfirmStatus
	ins.UpdatedAt = now
	if req.ConfirmStatus == claim.ConfirmLocked {
		ins.ConfirmerID = req.ConfirmerID
		ins.ConfirmerName = req.ConfirmerName
		ins.ConfirmedAt = now
	} else {
		ins.ConfirmerID = 0
		ins.ConfirmerName = ""
		ins.ConfirmedAt = 0
	}

	if err := s.db.WithContext(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	hasChild, _ := s.hasChildren(s.db.WithContext(ctx), ins.ID)
	ins.HasChildren = hasChild
	return ins, nil
}

func (s *ClaimImpl) BatchConfirmClaims(ctx context.Context, req *claim.BatchConfirmRequest) (int64, error) {
	if len(req.IDs) == 0 {
		return 0, errors.New("请先选择需要操作的记录")
	}
	if req.ConfirmStatus != claim.ConfirmPending && req.ConfirmStatus != claim.ConfirmLocked {
		return 0, errors.New("无效的核对状态")
	}
	now := time.Now().Unix()
	updates := map[string]interface{}{
		"confirm_status": req.ConfirmStatus,
		"updated_at":     now,
	}
	if req.ConfirmStatus == claim.ConfirmLocked {
		updates["confirmer_id"] = req.ConfirmerID
		updates["confirmer_name"] = req.ConfirmerName
		updates["confirmed_at"] = now
	} else {
		updates["confirmer_id"] = 0
		updates["confirmer_name"] = ""
		updates["confirmed_at"] = 0
	}
	res := s.db.WithContext(ctx).Model(&claim.Claim{}).Where("id IN ?", req.IDs).Updates(updates)
	return res.RowsAffected, res.Error
}

func (s *ClaimImpl) DeleteClaim(ctx context.Context, req *claim.DeleteClaimRequest) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ins := &claim.Claim{}
		if err := tx.Where("id = ?", req.ID).First(ins).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("领款记录不存在")
			}
			return err
		}

		isAdmin := req.CanConfirm || req.IsSuperAdmin
		if !isAdmin && !req.CanViewAll && ins.SubmitterID != req.OperatorID {
			return errors.New("只能删除本人登记的领款记录")
		}
		if ins.ConfirmStatus == claim.ConfirmLocked {
			return errors.New("该记录已经财务核对锁定，不可删除，请先由财务取消锁定")
		}
		if !isAdmin && ins.BizMonth != currentBizMonth() {
			return errors.New("历史月份记录已封账，普通用户不可删除")
		}

		hasChild, err := s.hasChildren(tx, ins.ID)
		if err != nil {
			return err
		}
		if hasChild {
			return errors.New("该记录下存在关联的转刊或撤稿流水，请先删除下游记录")
		}

		rootID := ins.RootID
		if err := tx.Delete(ins).Error; err != nil {
			return err
		}

		// 若删除的是下游转刊/撤稿单，自动同步恢复父单链表的最新追踪状态
		if rootID > 0 && rootID != ins.ID {
			if err := s.syncChainLatestStatus(tx, rootID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *ClaimImpl) ExportClaimsCSV(ctx context.Context, req *claim.QueryClaimRequest) ([]byte, string, error) {
	q := s.buildListBaseQuery(ctx, req)
	var items []*claim.Claim
	if err := q.Order("biz_date DESC, id DESC").Limit(5000).Find(&items).Error; err != nil {
		return nil, "", err
	}

	buf := &bytes.Buffer{}
	// 写入 UTF-8 BOM，确保 Excel 直接打开中文不乱码
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(buf)

	headers := []string{
		"ID", "业务类型", "归属月份", "业务日期", "文章信息",
		"业务成交价", "业务成本/不可退成本", "退还客户金额", "原刊损耗",
		"计入本月成交变动", "计入本月成本变动", "计入本月利润",
		"关联原单月份", "登记人", "核对状态", "核对人", "备注说明",
	}
	_ = w.Write(headers)

	var sumDealDelta, sumCostDelta, sumProfit float64
	for _, it := range items {
		sumDealDelta += it.DealDelta
		sumCostDelta += it.CostDelta
		sumProfit += it.Profit

		confirmText := "待核对"
		if it.ConfirmStatus == claim.ConfirmLocked {
			confirmText = "已确认"
		}
		_ = w.Write([]string{
			strconv.FormatInt(it.ID, 10),
			recordTypeLabel(it.RecordType),
			it.BizMonth,
			it.BizDate,
			it.ArticleInfo,
			fmt.Sprintf("%.2f", it.DealPrice),
			fmt.Sprintf("%.2f", it.Cost),
			fmt.Sprintf("%.2f", it.RefundAmount),
			fmt.Sprintf("%.2f", it.ExtraLoss),
			fmt.Sprintf("%.2f", it.DealDelta),
			fmt.Sprintf("%.2f", it.CostDelta),
			fmt.Sprintf("%.2f", it.Profit),
			it.OrigBizMonth,
			it.SubmitterName,
			confirmText,
			it.ConfirmerName,
			strings.ReplaceAll(it.Remark, "\n", " "),
		})
	}

	// 追加合计行
	_ = w.Write([]string{
		"合计", fmt.Sprintf("共 %d 笔", len(items)), strings.TrimSpace(req.BizMonth), "", "",
		"", "", "", "",
		fmt.Sprintf("%.2f", round2(sumDealDelta)),
		fmt.Sprintf("%.2f", round2(sumCostDelta)),
		fmt.Sprintf("%.2f", round2(sumProfit)),
		"", "", "", "", "",
	})
	w.Flush()

	monthTag := strings.TrimSpace(req.BizMonth)
	if monthTag == "" {
		monthTag = "全部月份"
	}
	filename := fmt.Sprintf("领款管理报表_%s_%s.csv", monthTag, time.Now().Format("20060102"))
	return buf.Bytes(), filename, nil
}
