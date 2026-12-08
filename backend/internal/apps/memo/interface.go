package memo

import "context"

type Service interface {
	QueryMemos(ctx context.Context, req *QueryMemoRequest) ([]*UserMemo, error)
	CreateMemo(ctx context.Context, req *CreateMemoRequest) (*UserMemo, error)
	UpdateMemo(ctx context.Context, req *UpdateMemoRequest) (*UserMemo, error)
	DeleteMemo(ctx context.Context, req *DeleteMemoRequest) error
}
