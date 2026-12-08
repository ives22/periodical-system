package impl

import (
	"context"
	"errors"
	"log"
	"periodical/conf"
	"periodical/internal/apps/memo"
	"strings"
	"time"

	"gorm.io/gorm"
)

type MemoImpl struct {
	db *gorm.DB
}

func NewMemoImpl() *MemoImpl {
	m := &MemoImpl{
		db: conf.C().MySQL.GetConn(),
	}
	m.ensureSchema()
	return m
}

// ensureSchema 启动时自动幂等建表，保障线上无感平滑升级
func (i *MemoImpl) ensureSchema() {
	createSQL := `CREATE TABLE IF NOT EXISTS user_memos (
		id int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
		user_id int unsigned NOT NULL COMMENT '归属用户ID',
		title varchar(120) NOT NULL DEFAULT '未命名备忘录' COMMENT '备忘录标题',
		content longtext COMMENT '备忘录正文(支持纯文本与Markdown)',
		is_pinned tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否置顶：0-否，1-是',
		created_at int NOT NULL DEFAULT 0 COMMENT '创建时间',
		updated_at int NOT NULL DEFAULT 0 COMMENT '更新时间',
		PRIMARY KEY (id),
		KEY idx_user_memos_user_id (user_id, is_pinned, updated_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户个人备忘录表';`
	if err := i.db.Exec(createSQL).Error; err != nil {
		log.Printf("自动初始化 user_memos 表警告: %v", err)
	}
}

func (i *MemoImpl) QueryMemos(ctx context.Context, req *memo.QueryMemoRequest) ([]*memo.UserMemo, error) {
	if req.UserID <= 0 {
		return nil, errors.New("无效的用户身份")
	}

	items := make([]*memo.UserMemo, 0)
	query := i.db.WithContext(ctx).Model(&memo.UserMemo{}).Where("user_id = ?", req.UserID)

	kw := strings.TrimSpace(req.Keyword)
	if kw != "" {
		likeKw := "%" + kw + "%"
		query = query.Where("(title LIKE ? OR content LIKE ?)", likeKw, likeKw)
	}

	if err := query.Order("is_pinned DESC, updated_at DESC, id DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (i *MemoImpl) CreateMemo(ctx context.Context, req *memo.CreateMemoRequest) (*memo.UserMemo, error) {
	if req.UserID <= 0 {
		return nil, errors.New("无效的用户身份")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "未命名备忘录"
	}
	if len([]rune(title)) > 120 {
		title = string([]rune(title)[:120])
	}

	pinned := 0
	if req.IsPinned == 1 {
		pinned = 1
	}

	now := time.Now().Unix()
	ins := &memo.UserMemo{
		UserID:    req.UserID,
		Title:     title,
		Content:   req.Content,
		IsPinned:  pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := i.db.WithContext(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *MemoImpl) UpdateMemo(ctx context.Context, req *memo.UpdateMemoRequest) (*memo.UserMemo, error) {
	if req.UserID <= 0 || req.ID <= 0 {
		return nil, errors.New("参数无效")
	}

	var existing memo.UserMemo
	if err := i.db.WithContext(ctx).Where("id = ? AND user_id = ?", req.ID, req.UserID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("备忘录不存在或无权访问")
		}
		return nil, err
	}

	updates := map[string]interface{}{
		"updated_at": time.Now().Unix(),
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			title = "未命名备忘录"
		}
		if len([]rune(title)) > 120 {
			title = string([]rune(title)[:120])
		}
		updates["title"] = title
		existing.Title = title
	}
	if req.Content != nil {
		updates["content"] = *req.Content
		existing.Content = *req.Content
	}
	if req.IsPinned != nil {
		pinned := 0
		if *req.IsPinned == 1 {
			pinned = 1
		}
		updates["is_pinned"] = pinned
		existing.IsPinned = pinned
	}
	existing.UpdatedAt = updates["updated_at"].(int64)

	if err := i.db.WithContext(ctx).Model(&memo.UserMemo{}).Where("id = ? AND user_id = ?", req.ID, req.UserID).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

func (i *MemoImpl) DeleteMemo(ctx context.Context, req *memo.DeleteMemoRequest) error {
	if req.UserID <= 0 || req.ID <= 0 {
		return errors.New("参数无效")
	}

	res := i.db.WithContext(ctx).Where("id = ? AND user_id = ?", req.ID, req.UserID).Delete(&memo.UserMemo{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("备忘录不存在或无权删除")
	}
	return nil
}
