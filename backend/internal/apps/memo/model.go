package memo

// UserMemo 用户个人备忘录模型
type UserMemo struct {
	ID        int64  `json:"id" gorm:"primaryKey;autoIncrement;column:id"`
	UserID    int64  `json:"user_id" gorm:"column:user_id;not null;index"`
	Title     string `json:"title" gorm:"column:title;type:varchar(120);not null;default:'未命名备忘录'"`
	Content   string `json:"content" gorm:"column:content;type:longtext"`
	IsPinned  int    `json:"is_pinned" gorm:"column:is_pinned;type:tinyint(1);not null;default:0"`
	CreatedAt int64  `json:"created_at" gorm:"column:created_at;not null;default:0"`
	UpdatedAt int64  `json:"updated_at" gorm:"column:updated_at;not null;default:0"`
}

func (UserMemo) TableName() string {
	return "user_memos"
}

type QueryMemoRequest struct {
	UserID  int64  `json:"user_id"`
	Keyword string `json:"keyword"`
}

type CreateMemoRequest struct {
	UserID   int64  `json:"-"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	IsPinned int    `json:"is_pinned"`
}

type UpdateMemoRequest struct {
	ID       int64   `json:"-"`
	UserID   int64   `json:"-"`
	Title    *string `json:"title"`
	Content  *string `json:"content"`
	IsPinned *int    `json:"is_pinned"`
}

type DeleteMemoRequest struct {
	ID     int64 `json:"-"`
	UserID int64 `json:"-"`
}
