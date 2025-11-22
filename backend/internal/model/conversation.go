package model

import (
	"context"
	"time"
)

// ConversationRepository 会话存储接口
// 未来可以实现 MySQL + Redis 的存储逻辑
type ConversationRepository interface {
	// Session 相关
	CreateSession(ctx context.Context, session *Session) error
	GetSession(ctx context.Context, sessionID string) (*Session, error)
	UpdateSession(ctx context.Context, session *Session) error
	DeleteSession(ctx context.Context, sessionID string) error
	ListUserSessions(ctx context.Context, userID string, limit, offset int) ([]*Session, error)

	// Message 相关
	CreateMessage(ctx context.Context, message *Message) error
	GetMessages(ctx context.Context, sessionID string, limit int) ([]*Message, error)
	DeleteMessages(ctx context.Context, sessionID string) error
}

// TODO: 未来实现
//
//	type mysqlRepository struct {
//		db    *gorm.DB
//		cache *redis.Client
//	}
//
//	func NewMySQLRepository(db *gorm.DB, cache *redis.Client) ConversationRepository {
//		return &mysqlRepository{
//			db:    db,
//			cache: cache,
//		}
//	}
//
// 实现接口方法...
// Session 会话表
type Session struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	SessionID string    `json:"session_id" gorm:"uniqueIndex;size:64;not null;comment:会话唯一标识"`
	UserID    string    `json:"user_id" gorm:"index;size:64;comment:用户ID"`
	Title     string    `json:"title" gorm:"size:255;comment:会话标题"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime;comment:更新时间"`
}

// TableName 指定表名
func (Session) TableName() string {
	return "sessions"
}

// Message 消息表
type Message struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	SessionID  string    `json:"session_id" gorm:"index;size:64;not null;comment:会话ID"`
	Role       string    `json:"role" gorm:"size:20;not null;comment:角色(user/assistant/system)"`
	Content    string    `json:"content" gorm:"type:text;not null;comment:消息内容"`
	TokenCount int       `json:"token_count" gorm:"default:0;comment:Token数量"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}

// CacheKey 缓存相关的辅助方法
type CacheKey struct{}

// SessionCacheKey 生成会话缓存键
func (CacheKey) SessionCacheKey(sessionID string) string {
	return "session:" + sessionID
}

// MessagesCacheKey 生成消息列表缓存键
func (CacheKey) MessagesCacheKey(sessionID string) string {
	return "messages:" + sessionID
}
