package refund

const (
	StatusPending  = 0 // 待退款
	StatusRefunded = 1 // 已退款
	StatusRejected = 2 // 已驳回

	ChannelWechat = "wechat" // 微信
	ChannelAlipay = "alipay" // 支付宝
	ChannelBank   = "bank"   // 银行卡
	ChannelOther  = "other"  // 其他
)

// Refund 退款申请主表模型
type Refund struct {
	ID            int64   `json:"id" gorm:"primaryKey;autoIncrement;column:id"`
	ArticleInfo   string  `json:"article_info" gorm:"column:article_info;type:varchar(500);not null"`
	RefundAmount  float64 `json:"refund_amount" gorm:"column:refund_amount;type:decimal(12,2);not null;default:0.00"`
	RefundChannel string  `json:"refund_channel" gorm:"column:refund_channel;type:varchar(20);not null;default:'wechat'"`
	PayeeName     string  `json:"payee_name" gorm:"column:payee_name;type:varchar(64);not null;default:''"`
	RefundAccount string  `json:"refund_account" gorm:"column:refund_account;type:varchar(255);not null;default:''"`
	RefundReason  string  `json:"refund_reason" gorm:"column:refund_reason;type:varchar(255);not null;default:''"`
	Remark        string  `json:"remark" gorm:"column:remark;type:text"`
	Status        int     `json:"status" gorm:"column:status;type:tinyint(1);not null;default:0"`
	RejectReason  string  `json:"reject_reason" gorm:"column:reject_reason;type:varchar(500);not null;default:''"`

	SubmitterID   int64  `json:"submitter_id" gorm:"column:submitter_id;not null;index"`
	SubmitterName string `json:"submitter_name" gorm:"column:submitter_name;type:varchar(64);not null;default:''"`
	ProcessorID   int64  `json:"processor_id" gorm:"column:processor_id;not null;default:0"`
	ProcessorName string `json:"processor_name" gorm:"column:processor_name;type:varchar(64);not null;default:''"`
	RefundedAt    int64  `json:"refunded_at" gorm:"column:refunded_at;not null;default:0"`

	QrcodeFilePath string `json:"-" gorm:"column:qrcode_file_path;type:varchar(500);not null;default:''"`
	QrcodeFileName string `json:"qrcode_file_name" gorm:"column:qrcode_file_name;type:varchar(255);not null;default:''"`
	QrcodeFileExt  string `json:"qrcode_file_ext" gorm:"column:qrcode_file_ext;type:varchar(20);not null;default:''"`
	QrcodeFileSize int64  `json:"qrcode_file_size" gorm:"column:qrcode_file_size;not null;default:0"`
	HasQrcode      bool   `json:"has_qrcode" gorm:"-"`

	Qrcode2FilePath string `json:"-" gorm:"column:qrcode2_file_path;type:varchar(500);not null;default:''"`
	Qrcode2FileName string `json:"qrcode2_file_name" gorm:"column:qrcode2_file_name;type:varchar(255);not null;default:''"`
	Qrcode2FileExt  string `json:"qrcode2_file_ext" gorm:"column:qrcode2_file_ext;type:varchar(20);not null;default:''"`
	Qrcode2FileSize int64  `json:"qrcode2_file_size" gorm:"column:qrcode2_file_size;not null;default:0"`
	HasQrcode2      bool   `json:"has_qrcode2" gorm:"-"`
	QrcodeCount     int    `json:"qrcode_count" gorm:"-"`

	VoucherFilePath string `json:"-" gorm:"column:voucher_file_path;type:varchar(500);not null;default:''"`
	VoucherFileName string `json:"voucher_file_name" gorm:"column:voucher_file_name;type:varchar(255);not null;default:''"`
	VoucherFileExt  string `json:"voucher_file_ext" gorm:"column:voucher_file_ext;type:varchar(20);not null;default:''"`
	VoucherFileSize int64  `json:"voucher_file_size" gorm:"column:voucher_file_size;not null;default:0"`
	HasVoucher      bool   `json:"has_voucher" gorm:"-"`

	CreatedAt int64 `json:"created_at" gorm:"column:created_at;not null;default:0"`
	UpdatedAt int64 `json:"updated_at" gorm:"column:updated_at;not null;default:0"`
}

func (Refund) TableName() string {
	return "refunds"
}

func (r *Refund) FillDerivedFields() {
	has1 := r.QrcodeFilePath != ""
	has2 := r.Qrcode2FilePath != ""
	r.HasQrcode = has1 || has2
	r.HasQrcode2 = has2
	count := 0
	if has1 {
		count++
	}
	if has2 {
		count++
	}
	r.QrcodeCount = count
	r.HasVoucher = r.VoucherFilePath != ""
}

type QueryRefundRequest struct {
	PageNumber    int    `json:"page_number"`
	PageSize      int    `json:"page_size"`
	Keyword       string `json:"keyword"`
	Status        *int   `json:"status"`
	RefundChannel string `json:"refund_channel"`
	SubmitterName string `json:"submitter_name"`
	CreatedStart  string `json:"created_start"`
	CreatedEnd    string `json:"created_end"`

	CurrentUserID int64 `json:"-"`
	CanViewAll    bool  `json:"-"`
}

func NewQueryRefundRequest() *QueryRefundRequest {
	return &QueryRefundRequest{
		PageNumber: 1,
		PageSize:   15,
	}
}

func (r *QueryRefundRequest) Offset() int {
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

type RefundSummary struct {
	PendingCount     int64   `json:"pending_count"`
	RefundedCount    int64   `json:"refunded_count"`
	RejectedCount    int64   `json:"rejected_count"`
	MonthTotalAmount float64 `json:"month_total_amount"`
	MonthTotalCount  int64   `json:"month_total_count"`
}

type QueryRefundResponse struct {
	Total   int64         `json:"total"`
	Items   []*Refund     `json:"items"`
	Summary RefundSummary `json:"summary"`
}

type UploadedFile struct {
	OrigName string
	Ext      string
	Size     int64
	Content  []byte
}

type CreateRefundRequest struct {
	ArticleInfo   string
	RefundAmount  float64
	RefundChannel string
	PayeeName     string
	RefundAccount string
	RefundReason  string
	Remark        string
	QrcodeFile    *UploadedFile
	QrcodeFile2   *UploadedFile

	SubmitterID   int64
	SubmitterName string
}

type UpdateRefundRequest struct {
	ID            int64
	ArticleInfo   string
	RefundAmount  float64
	RefundChannel string
	PayeeName     string
	RefundAccount string
	RefundReason  string
	Remark        string
	QrcodeFile    *UploadedFile
	QrcodeFile2   *UploadedFile
	RemoveQrcode  bool
	RemoveQrcode2 bool

	OperatorID   int64
	CanProcess   bool
	CanViewAll   bool
	IsSuperAdmin bool
}

type UploadVoucherRequest struct {
	ID            int64
	ProcessorID   int64
	ProcessorName string
	RefundedAt    int64
	Remark        *string
	File          *UploadedFile
}

type RejectRefundRequest struct {
	ID            int64  `json:"-"`
	Reason        string `json:"reason"`
	ProcessorID   int64  `json:"-"`
	ProcessorName string `json:"-"`
}

type DeleteRefundRequest struct {
	ID           int64
	OperatorID   int64
	CanProcess   bool
	CanViewAll   bool
	IsSuperAdmin bool
}

type GetRefundFileResult struct {
	AbsPath      string
	FileName     string
	FileExt      string
	ArticleInfo  string
	RefundAmount float64
	Kind         string
}
