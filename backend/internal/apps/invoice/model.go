package invoice

const (
	StatusPending  = 0 // 待开票
	StatusIssued   = 1 // 已开票
	StatusRejected = 2 // 已驳回

	InvoiceTypeNormal  = "normal"  // 电子普票
	InvoiceTypeSpecial = "special" // 电子专票
)

// Invoice 发票管理主表模型
type Invoice struct {
	ID           int64   `json:"id" gorm:"primaryKey;autoIncrement;column:id"`
	Title        string  `json:"title" gorm:"column:title;type:varchar(200);not null"`
	TaxNumber    string  `json:"tax_number" gorm:"column:tax_number;type:varchar(64);not null;default:''"`
	InvoiceType  string  `json:"invoice_type" gorm:"column:invoice_type;type:varchar(20);not null;default:'normal'"`
	Content      string  `json:"content" gorm:"column:content;type:varchar(500);not null"`
	Amount       float64 `json:"amount" gorm:"column:amount;type:decimal(12,2);not null;default:0.00"`
	TaxAmount    float64 `json:"tax_amount" gorm:"column:tax_amount;type:decimal(12,2);not null;default:0.00"`
	Remark       string  `json:"remark" gorm:"column:remark;type:text"`
	Status       int     `json:"status" gorm:"column:status;type:tinyint(1);not null;default:0"`
	RejectReason string  `json:"reject_reason" gorm:"column:reject_reason;type:varchar(500);not null;default:''"`

	SubmitterID   int64  `json:"submitter_id" gorm:"column:submitter_id;not null;index"`
	SubmitterName string `json:"submitter_name" gorm:"column:submitter_name;type:varchar(64);not null;default:''"`
	IssuerID      int64  `json:"issuer_id" gorm:"column:issuer_id;not null;default:0"`
	IssuerName    string `json:"issuer_name" gorm:"column:issuer_name;type:varchar(64);not null;default:''"`
	IssuedAt      int64  `json:"issued_at" gorm:"column:issued_at;not null;default:0"`

	FilePath string `json:"-" gorm:"column:file_path;type:varchar(500);not null;default:''"`
	FileName string `json:"file_name" gorm:"column:file_name;type:varchar(255);not null;default:''"`
	FileExt  string `json:"file_ext" gorm:"column:file_ext;type:varchar(20);not null;default:''"`
	FileSize int64  `json:"file_size" gorm:"column:file_size;not null;default:0"`
	HasFile  bool   `json:"has_file" gorm:"-"`

	CreatedAt int64 `json:"created_at" gorm:"column:created_at;not null;default:0"`
	UpdatedAt int64 `json:"updated_at" gorm:"column:updated_at;not null;default:0"`
}

func (Invoice) TableName() string {
	return "invoices"
}

func (inv *Invoice) FillDerivedFields() {
	inv.HasFile = inv.FilePath != ""
}

type QueryInvoiceRequest struct {
	PageNumber    int    `json:"page_number"`
	PageSize      int    `json:"page_size"`
	Keyword       string `json:"keyword"`        // 匹配抬头、税号、内容、备注
	Status        *int   `json:"status"`         // nil表示全部；0-待开票，1-已开票，2-已驳回
	InvoiceType   string `json:"invoice_type"`   // normal / special
	SubmitterName string `json:"submitter_name"` // 提交人筛选
	CreatedStart  string `json:"created_start"`  // YYYY-MM-DD
	CreatedEnd    string `json:"created_end"`    // YYYY-MM-DD
	IssuedStart   string `json:"issued_start"`   // YYYY-MM-DD
	IssuedEnd     string `json:"issued_end"`     // YYYY-MM-DD

	CurrentUserID int64 `json:"-"`
	CanViewAll    bool  `json:"-"`
}

func NewQueryInvoiceRequest() *QueryInvoiceRequest {
	return &QueryInvoiceRequest{
		PageNumber: 1,
		PageSize:   15,
	}
}

func (r *QueryInvoiceRequest) Offset() int {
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

type InvoiceSummary struct {
	PendingCount   int64   `json:"pending_count"`
	IssuedCount    int64   `json:"issued_count"`
	RejectedCount  int64   `json:"rejected_count"`
	TotalAmount    float64 `json:"total_amount"`
	TotalTaxAmount float64 `json:"total_tax_amount"`
}

type QueryInvoiceResponse struct {
	Total   int64          `json:"total"`
	Items   []*Invoice     `json:"items"`
	Summary InvoiceSummary `json:"summary"`
}

type CreateInvoiceRequest struct {
	Title       string  `json:"title"`
	TaxNumber   string  `json:"tax_number"`
	InvoiceType string  `json:"invoice_type"`
	Content     string  `json:"content"`
	Amount      float64 `json:"amount"`
	TaxAmount   float64 `json:"tax_amount"`
	Remark      string  `json:"remark"`

	SubmitterID   int64  `json:"-"`
	SubmitterName string `json:"-"`
}

type UpdateInvoiceRequest struct {
	ID          int64   `json:"-"`
	Title       string  `json:"title"`
	TaxNumber   string  `json:"tax_number"`
	InvoiceType string  `json:"invoice_type"`
	Content     string  `json:"content"`
	Amount      float64 `json:"amount"`
	TaxAmount   float64 `json:"tax_amount"`
	Remark      string  `json:"remark"`

	OperatorID    int64 `json:"-"`
	CanUpload     bool  `json:"-"`
	CanViewAll    bool  `json:"-"`
	IsSuperAdmin  bool  `json:"-"`
}

type UploadInvoiceFileRequest struct {
	ID          int64
	IssuerID    int64
	IssuerName  string
	IssuedAt    int64
	Remark      *string
	OrigName    string
	Ext         string
	FileSize    int64
	FileContent []byte
}

type RejectInvoiceRequest struct {
	ID         int64  `json:"-"`
	Reason     string `json:"reason"`
	IssuerID   int64  `json:"-"`
	IssuerName string `json:"-"`
}

type DeleteInvoiceRequest struct {
	ID           int64
	OperatorID   int64
	CanUpload    bool
	CanViewAll   bool
	IsSuperAdmin bool
}

type GetInvoiceFileResult struct {
	AbsPath  string
	FileName string
	FileExt  string
	Title    string
	Amount   float64
}
