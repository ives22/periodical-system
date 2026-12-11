package invoice

import "context"

type Service interface {
	QueryInvoices(ctx context.Context, req *QueryInvoiceRequest) (*QueryInvoiceResponse, error)
	GetInvoice(ctx context.Context, id int64, operatorID int64, canViewAll bool) (*Invoice, error)
	CreateInvoice(ctx context.Context, req *CreateInvoiceRequest) (*Invoice, error)
	UpdateInvoice(ctx context.Context, req *UpdateInvoiceRequest) (*Invoice, error)
	UploadInvoiceFile(ctx context.Context, req *UploadInvoiceFileRequest) (*Invoice, error)
	RejectInvoice(ctx context.Context, req *RejectInvoiceRequest) (*Invoice, error)
	DeleteInvoice(ctx context.Context, req *DeleteInvoiceRequest) error
	GetInvoiceFile(ctx context.Context, id int64, operatorID int64, canViewAll bool) (*GetInvoiceFileResult, error)
}
