package refund

import "context"

type Service interface {
	QueryRefunds(ctx context.Context, req *QueryRefundRequest) (*QueryRefundResponse, error)
	GetRefund(ctx context.Context, id int64, operatorID int64, canViewAll bool) (*Refund, error)
	CreateRefund(ctx context.Context, req *CreateRefundRequest) (*Refund, error)
	UpdateRefund(ctx context.Context, req *UpdateRefundRequest) (*Refund, error)
	UploadVoucher(ctx context.Context, req *UploadVoucherRequest) (*Refund, error)
	RejectRefund(ctx context.Context, req *RejectRefundRequest) (*Refund, error)
	DeleteRefund(ctx context.Context, req *DeleteRefundRequest) error
	GetRefundFile(ctx context.Context, id int64, kind string, operatorID int64, canViewAll bool) (*GetRefundFileResult, error)
}
