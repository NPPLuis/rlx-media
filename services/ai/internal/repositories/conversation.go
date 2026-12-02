package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// ConversationRepository reads and writes the assistant conversations and
// their messages.
type ConversationRepository struct{ db *gorm.DB }

// ConversationFilter narrows and orders a listing of one person's
// conversations about a brand.
type ConversationFilter struct {
	Editor    string     // empty for every editor
	SubjectID *uuid.UUID // nil for every subject
	Sort      string     // one of the keys of conversationSorts
	Page
}

var conversationSorts = map[string]string{
	"updated_at":  "updated_at ASC, id ASC",
	"-updated_at": "updated_at DESC, id DESC",
	"created_at":  "created_at ASC, id ASC",
	"-created_at": "created_at DESC, id DESC",
}

// ValidConversationSort reports whether sort is an accepted ordering.
func ValidConversationSort(sort string) bool {
	_, ok := conversationSorts[sort]
	return ok
}

func (r *ConversationRepository) Create(ctx context.Context, c *models.Conversation) error {
	return translate(r.db.WithContext(ctx).Create(c).Error)
}

func (r *ConversationRepository) Find(ctx context.Context, id uuid.UUID) (*models.Conversation, error) {
	var c models.Conversation
	if err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &c, nil
}

// FindForUpdate loads the conversation and locks its row until the
// transaction ends, so two turns cannot interleave.
func (r *ConversationRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Conversation, error) {
	var c models.Conversation
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&c, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &c, nil
}

// List returns one page of a person's conversations about a brand.
func (r *ConversationRepository) List(ctx context.Context, brandID, userID uuid.UUID, f ConversationFilter) ([]models.Conversation, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Conversation{}).Where("brand_id = ? AND user_id = ?", brandID, userID)
	if f.Editor != "" {
		q = q.Where("editor = ?", f.Editor)
	}
	if f.SubjectID != nil {
		q = q.Where("subject_id = ?", *f.SubjectID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := conversationSorts[f.Sort]
	if !ok {
		order = conversationSorts["-updated_at"]
	}
	var out []models.Conversation
	err := q.Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&out).Error
	return out, total, translate(err)
}

// Save writes the fields a turn changes.
func (r *ConversationRepository) Save(ctx context.Context, c *models.Conversation) error {
	res := r.db.WithContext(ctx).Model(c).
		Select("title", "status", "error", "tools", "tool_results", "message_count", "updated_at").
		Updates(c)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// AddMessage appends a message.
func (r *ConversationRepository) AddMessage(ctx context.Context, m *models.ConversationMessage) error {
	return translate(r.db.WithContext(ctx).Create(m).Error)
}

// Messages returns every message of a conversation in order.
func (r *ConversationRepository) Messages(ctx context.Context, id uuid.UUID) ([]models.ConversationMessage, error) {
	var out []models.ConversationMessage
	err := r.db.WithContext(ctx).Where("conversation_id = ?", id).Order("seq").Find(&out).Error
	return out, translate(err)
}

// Delete removes a conversation and its messages.
func (r *ConversationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Conversation{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteAllForBrand removes every conversation about the brand and returns
// them.
func (r *ConversationRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) ([]models.Conversation, error) {
	var removed []models.Conversation
	err := r.db.WithContext(ctx).Raw("DELETE FROM conversations WHERE brand_id = ? RETURNING *", brandID).Scan(&removed).Error
	return removed, translate(err)
}

// FailRunning marks every running conversation failed with reason and
// returns how many there were.
func (r *ConversationRepository) FailRunning(ctx context.Context, reason string, at time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Model(&models.Conversation{}).
		Where("status = ?", models.ConversationRunning).
		Updates(map[string]any{"status": models.ConversationFailed, "error": reason, "updated_at": at})
	return res.RowsAffected, translate(res.Error)
}
