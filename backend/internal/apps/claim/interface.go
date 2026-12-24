package claim

import "context"

type Service interface {
	QueryClaims(ctx context.Context, req *QueryClaimRequest) (*QueryClaimResponse, error)
	GetClaimDetail(ctx context.Context, id int64, currentUserID int64, canViewAll bool) (*ClaimDetailResponse, error)
	ListLinkOptions(ctx context.Context, keyword string, currentUserID int64, canViewAll bool) ([]*LinkOption, error)
	ListSubmitterStats(ctx context.Context, bizMonth string, currentUserID int64, canViewAll bool) ([]*SubmitterStat, error)
	CreateClaim(ctx context.Context, req *CreateClaimRequest) (*Claim, error)
	UpdateClaim(ctx context.Context, req *UpdateClaimRequest) (*Claim, error)
	ConfirmClaim(ctx context.Context, req *ConfirmClaimRequest) (*Claim, error)
	BatchConfirmClaims(ctx context.Context, req *BatchConfirmRequest) (int64, error)
	DeleteClaim(ctx context.Context, req *DeleteClaimRequest) error
	ExportClaimsCSV(ctx context.Context, req *QueryClaimRequest) ([]byte, string, error)
}
