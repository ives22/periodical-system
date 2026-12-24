package claim

const (
	TypeClaim    = "claim"    // 领款
	TypeTransfer = "transfer" // 转刊
	TypeWithdraw = "withdraw" // 撤稿

	LatestNormal      = "normal"      // 正常
	LatestTransferred = "transferred" // 后续已转刊
	LatestWithdrawn   = "withdrawn"   // 后续已撤稿

	ConfirmPending = 0 // 待核对
	ConfirmLocked  = 1 // 已确认锁定
)

// Claim 领款管理月度流水账模型（不可变追加模式：领款/转刊/撤稿各为独立流水，按 biz_month 归属核算）
type Claim struct {
	ID         int64  `json:"id" gorm:"primaryKey;autoIncrement;column:id"`
	RecordType string `json:"record_type" gorm:"column:record_type;type:varchar(20);not null;default:'claim';index"`
	RootID     int64  `json:"root_id" gorm:"column:root_id;not null;default:0;index"`
	ParentID   int64  `json:"parent_id" gorm:"column:parent_id;not null;default:0;index"`

	ArticleInfo string `json:"article_info" gorm:"column:article_info;type:varchar(500);not null"`
	BizDate     string `json:"biz_date" gorm:"column:biz_date;type:varchar(10);not null;default:''"`
	BizMonth    string `json:"biz_month" gorm:"column:biz_month;type:varchar(7);not null;default:'';index"`

	// 业务原始数值（用于界面直观展示与核对）
	DealPrice    float64 `json:"deal_price" gorm:"column:deal_price;type:decimal(12,2);not null;default:0.00"`
	Cost         float64 `json:"cost" gorm:"column:cost;type:decimal(12,2);not null;default:0.00"`
	RefundAmount float64 `json:"refund_amount" gorm:"column:refund_amount;type:decimal(12,2);not null;default:0.00"`
	ExtraLoss    float64 `json:"extra_loss" gorm:"column:extra_loss;type:decimal(12,2);not null;default:0.00"`

	// 原单快照（仅转刊/撤稿记录保存，便于列表角标与公式还原）
	OrigDealPrice float64 `json:"orig_deal_price" gorm:"column:orig_deal_price;type:decimal(12,2);not null;default:0.00"`
	OrigCost      float64 `json:"orig_cost" gorm:"column:orig_cost;type:decimal(12,2);not null;default:0.00"`
	OrigProfit    float64 `json:"orig_profit" gorm:"column:orig_profit;type:decimal(12,2);not null;default:0.00"`
	OrigBizMonth  string  `json:"orig_biz_month" gorm:"column:orig_biz_month;type:varchar(7);not null;default:''"`

	// 计入当月核算的净变动值（满足严格会计恒等式：deal_delta - cost_delta = profit）
	DealDelta      float64 `json:"deal_delta" gorm:"column:deal_delta;type:decimal(12,2);not null;default:0.00"`
	CostDelta      float64 `json:"cost_delta" gorm:"column:cost_delta;type:decimal(12,2);not null;default:0.00"`
	Profit         float64 `json:"profit" gorm:"column:profit;type:decimal(12,2);not null;default:0.00"`
	IsManualProfit int     `json:"is_manual_profit" gorm:"column:is_manual_profit;type:tinyint(1);not null;default:0"`

	// 状态与追踪
	LatestStatus  string `json:"latest_status" gorm:"column:latest_status;type:varchar(20);not null;default:'normal'"`
	ConfirmStatus int    `json:"confirm_status" gorm:"column:confirm_status;type:tinyint(1);not null;default:0;index"`
	Remark        string `json:"remark" gorm:"column:remark;type:text"`

	SubmitterID   int64  `json:"submitter_id" gorm:"column:submitter_id;not null;index"`
	SubmitterName string `json:"submitter_name" gorm:"column:submitter_name;type:varchar(64);not null;default:''"`
	ConfirmerID   int64  `json:"confirmer_id" gorm:"column:confirmer_id;not null;default:0"`
	ConfirmerName string `json:"confirmer_name" gorm:"column:confirmer_name;type:varchar(64);not null;default:''"`
	ConfirmedAt   int64  `json:"confirmed_at" gorm:"column:confirmed_at;not null;default:0"`

	CreatedAt int64 `json:"created_at" gorm:"column:created_at;not null;default:0"`
	UpdatedAt int64 `json:"updated_at" gorm:"column:updated_at;not null;default:0"`

	// 派生字段：是否存在下游关联单（供前端控制按钮展示）
	HasChildren bool `json:"has_children" gorm:"-"`
}

func (Claim) TableName() string {
	return "claims"
}

type QueryClaimRequest struct {
	PageNumber    int    `json:"page_number"`
	PageSize      int    `json:"page_size"`
	BizMonth      string `json:"biz_month"`      // YYYY-MM，空字符串表示查全部月份
	Keyword       string `json:"keyword"`        // 搜索文章信息/备注
	RecordType    string `json:"record_type"`    // claim / transfer / withdraw
	SubmitterName string `json:"submitter_name"` // 业务员模糊搜索（仅 view_all 生效）
	ConfirmStatus *int   `json:"confirm_status"` // 0 / 1

	CurrentUserID int64 `json:"-"`
	CanViewAll    bool  `json:"-"`
}

func NewQueryClaimRequest() *QueryClaimRequest {
	return &QueryClaimRequest{
		PageNumber: 1,
		PageSize:   15,
	}
}

func (r *QueryClaimRequest) Offset() int {
	if r.PageNumber < 1 {
		r.PageNumber = 1
	}
	if r.PageSize < 1 {
		r.PageSize = 15
	}
	if r.PageSize > 200 {
		r.PageSize = 200
	}
	return (r.PageNumber - 1) * r.PageSize
}

type ClaimSummary struct {
	BizMonth            string  `json:"biz_month"`
	TotalCount          int64   `json:"total_count"`
	ClaimCount          int64   `json:"claim_count"`
	TransferCount       int64   `json:"transfer_count"`
	WithdrawCount       int64   `json:"withdraw_count"`
	NetDealAmount       float64 `json:"net_deal_amount"`
	NetCostAmount       float64 `json:"net_cost_amount"`
	NetProfitAmount     float64 `json:"net_profit_amount"`
	PendingConfirmCount int64   `json:"pending_confirm_count"`
	ConfirmedCount      int64   `json:"confirmed_count"`
}

type QueryClaimResponse struct {
	Total   int64        `json:"total"`
	Items   []*Claim     `json:"items"`
	Summary ClaimSummary `json:"summary"`
}

type ClaimDetailResponse struct {
	Item            *Claim   `json:"item"`
	Chain           []*Claim `json:"chain"`
	ChainDealTotal  float64  `json:"chain_deal_total"`
	ChainCostTotal  float64  `json:"chain_cost_total"`
	ChainProfitTotal float64 `json:"chain_profit_total"`
}

// LinkOption 可用于关联发起转刊/撤稿的原单简要信息（含链条当前累计数值）
type LinkOption struct {
	ID              int64   `json:"id"`
	RootID          int64   `json:"root_id"`
	RecordType      string  `json:"record_type"`
	ArticleInfo     string  `json:"article_info"`
	BizDate         string  `json:"biz_date"`
	BizMonth        string  `json:"biz_month"`
	SubmitterName   string  `json:"submitter_name"`
	ChainDealTotal  float64 `json:"chain_deal_total"`
	ChainCostTotal  float64 `json:"chain_cost_total"`
	ChainProfitTotal float64 `json:"chain_profit_total"`
}

type SubmitterStat struct {
	SubmitterID     int64   `json:"submitter_id"`
	SubmitterName   string  `json:"submitter_name"`
	TotalCount      int64   `json:"total_count"`
	ClaimCount      int64   `json:"claim_count"`
	TransferCount   int64   `json:"transfer_count"`
	WithdrawCount   int64   `json:"withdraw_count"`
	NetDealAmount   float64 `json:"net_deal_amount"`
	NetCostAmount   float64 `json:"net_cost_amount"`
	NetProfitAmount float64 `json:"net_profit_amount"`
	ConfirmedCount  int64   `json:"confirmed_count"`
}

type CreateClaimRequest struct {
	RecordType    string  `json:"record_type"`
	ParentID      int64   `json:"parent_id"`
	ArticleInfo   string  `json:"article_info"`
	BizDate       string  `json:"biz_date"`
	DealPrice     float64 `json:"deal_price"`
	Cost          float64 `json:"cost"`
	RefundAmount  float64 `json:"refund_amount"`
	ExtraLoss     float64 `json:"extra_loss"`
	OrigDealPrice float64 `json:"orig_deal_price"` // 仅独立补录（parent_id=0）转刊/撤稿时使用
	OrigCost      float64 `json:"orig_cost"`       // 仅独立补录（parent_id=0）转刊/撤稿时使用
	OrigBizMonth  string  `json:"orig_biz_month"`  // 仅独立补录时可选填原月份
	IsManualProfit bool   `json:"is_manual_profit"`
	ManualProfit  float64 `json:"manual_profit"`
	Remark        string  `json:"remark"`

	SubmitterID   int64  `json:"-"`
	SubmitterName string `json:"-"`
	CanViewAll    bool   `json:"-"`
}

type UpdateClaimRequest struct {
	ID             int64   `json:"-"`
	ArticleInfo    string  `json:"article_info"`
	BizDate        string  `json:"biz_date"`
	DealPrice      float64 `json:"deal_price"`
	Cost           float64 `json:"cost"`
	RefundAmount   float64 `json:"refund_amount"`
	ExtraLoss      float64 `json:"extra_loss"`
	OrigDealPrice  float64 `json:"orig_deal_price"`
	OrigCost       float64 `json:"orig_cost"`
	OrigBizMonth   string  `json:"orig_biz_month"`
	IsManualProfit bool    `json:"is_manual_profit"`
	ManualProfit   float64 `json:"manual_profit"`
	Remark         string  `json:"remark"`

	OperatorID   int64 `json:"-"`
	CanConfirm   bool  `json:"-"`
	CanViewAll   bool  `json:"-"`
	IsSuperAdmin bool  `json:"-"`
}

type ConfirmClaimRequest struct {
	ID            int64 `json:"-"`
	ConfirmStatus int   `json:"confirm_status"` // 1-确认锁定，0-取消锁定
	ConfirmerID   int64 `json:"-"`
	ConfirmerName string `json:"-"`
}

type BatchConfirmRequest struct {
	IDs           []int64 `json:"ids"`
	ConfirmStatus int     `json:"confirm_status"`
	ConfirmerID   int64   `json:"-"`
	ConfirmerName string  `json:"-"`
}

type DeleteClaimRequest struct {
	ID           int64
	OperatorID   int64
	CanConfirm   bool
	CanViewAll   bool
	IsSuperAdmin bool
}
