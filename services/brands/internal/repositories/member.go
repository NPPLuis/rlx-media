package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// MemberRepository reads and writes brand memberships.
type MemberRepository struct{ db *gorm.DB }

// CollaboratorRow is a membership with the member's account details. The
// details are empty when the account has not been copied from auth yet.
type CollaboratorRow struct {
	models.BrandMember `gorm:"embedded"`
	Name               string
	Email              string
	AvatarURL          string
}

func (r *MemberRepository) Create(ctx context.Context, member *models.BrandMember) error {
	return translate(r.db.WithContext(ctx).Create(member).Error)
}

func (r *MemberRepository) Find(ctx context.Context, brandID, userID uuid.UUID) (*models.BrandMember, error) {
	var member models.BrandMember
	err := r.db.WithContext(ctx).First(&member, "brand_id = ? AND user_id = ?", brandID, userID).Error
	if err != nil {
		return nil, translate(err)
	}
	return &member, nil
}

// FindRow returns one membership with the account details.
func (r *MemberRepository) FindRow(ctx context.Context, brandID, userID uuid.UUID) (*CollaboratorRow, error) {
	var rows []CollaboratorRow
	err := r.rows(ctx).Where("m.brand_id = ? AND m.user_id = ?", brandID, userID).Limit(1).Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (r *MemberRepository) SetRole(ctx context.Context, brandID, userID uuid.UUID, role string) error {
	res := r.db.WithContext(ctx).Model(&models.BrandMember{}).
		Where("brand_id = ? AND user_id = ?", brandID, userID).
		Update("role", role)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MemberRepository) Delete(ctx context.Context, brandID, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.BrandMember{}, "brand_id = ? AND user_id = ?", brandID, userID)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteAllForUser removes userID from every brand and returns the
// memberships that were removed.
func (r *MemberRepository) DeleteAllForUser(ctx context.Context, userID uuid.UUID) ([]models.BrandMember, error) {
	var removed []models.BrandMember
	err := r.db.WithContext(ctx).
		Raw("DELETE FROM brand_members WHERE user_id = ? RETURNING *", userID).
		Scan(&removed).Error
	return removed, translate(err)
}

// List returns one page of a brand's members, the owner first, then in the
// order they were added.
func (r *MemberRepository) List(ctx context.Context, brandID uuid.UUID, p Page) ([]CollaboratorRow, int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&models.BrandMember{}).Where("brand_id = ?", brandID).Count(&total).Error
	if err != nil {
		return nil, 0, translate(err)
	}
	var rows []CollaboratorRow
	err = r.rows(ctx).Where("m.brand_id = ?", brandID).
		Order("(m.role = 'owner') DESC, m.created_at ASC, m.user_id ASC").
		Limit(p.PerPage).Offset(p.offset()).
		Scan(&rows).Error
	return rows, total, translate(err)
}

func (r *MemberRepository) rows(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("brand_members AS m").
		Select("m.*, coalesce(u.name, '') AS name, coalesce(u.email, '') AS email, coalesce(u.avatar_url, '') AS avatar_url").
		Joins("LEFT JOIN users u ON u.id = m.user_id")
}
