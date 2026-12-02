package repositories

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// FolderRepository reads and writes the folders of a brand's library.
type FolderRepository struct{ db *gorm.DB }

// FolderRow is a folder with the number of folders and files directly in it.
type FolderRow struct {
	models.Folder `gorm:"embedded"`
	FolderCount   int64
	ResourceCount int64
}

// FolderFilter narrows and orders a folder listing.
type FolderFilter struct {
	Query  string      // matches the folder name, case-insensitive
	Parent FolderScope // the zero value lists the top of the library
	Sort   string      // one of the keys of folderSorts
	Page
}

var folderSorts = map[string]string{
	"name":        "lower(f.name) ASC, f.id ASC",
	"-name":       "lower(f.name) DESC, f.id DESC",
	"created_at":  "f.created_at ASC, f.id ASC",
	"-created_at": "f.created_at DESC, f.id DESC",
	"updated_at":  "f.updated_at ASC, f.id ASC",
	"-updated_at": "f.updated_at DESC, f.id DESC",
}

// ValidFolderSort reports whether sort is an accepted ordering.
func ValidFolderSort(sort string) bool {
	_, ok := folderSorts[sort]
	return ok
}

const folderRowColumns = `f.*,
	(SELECT count(*) FROM folders c WHERE c.parent_id = f.id) AS folder_count,
	(SELECT count(*) FROM resources r WHERE r.folder_id = f.id) AS resource_count`

func (r *FolderRepository) Create(ctx context.Context, folder *models.Folder) error {
	return translate(r.db.WithContext(ctx).Create(folder).Error)
}

// Save writes every column of the folder. A name taken by a sibling returns
// ErrDuplicate.
func (r *FolderRepository) Save(ctx context.Context, folder *models.Folder) error {
	return translate(r.db.WithContext(ctx).Save(folder).Error)
}

// Find returns a folder of the brand.
func (r *FolderRepository) Find(ctx context.Context, brandID, id uuid.UUID) (*models.Folder, error) {
	var folder models.Folder
	err := r.db.WithContext(ctx).First(&folder, "brand_id = ? AND id = ?", brandID, id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &folder, nil
}

// FindRow returns a folder of the brand with its counts.
func (r *FolderRepository) FindRow(ctx context.Context, brandID, id uuid.UUID) (*FolderRow, error) {
	var rows []FolderRow
	err := r.db.WithContext(ctx).Table("folders AS f").Select(folderRowColumns).
		Where("f.brand_id = ? AND f.id = ?", brandID, id).Limit(1).Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

// Delete removes a folder.
func (r *FolderRepository) Delete(ctx context.Context, brandID, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Folder{}, "brand_id = ? AND id = ?", brandID, id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns one page of a brand's folders and the total matching.
func (r *FolderRepository) List(ctx context.Context, brandID uuid.UUID, f FolderFilter) ([]FolderRow, int64, error) {
	base := func() *gorm.DB {
		q := r.db.WithContext(ctx).Table("folders AS f").Where("f.brand_id = ?", brandID)
		if f.Query != "" {
			q = q.Where("f.name ILIKE ?", "%"+escapeLike(f.Query)+"%")
		}
		switch {
		case f.Parent.All:
		case f.Parent.ID == nil:
			q = q.Where("f.parent_id IS NULL")
		default:
			q = q.Where("f.parent_id = ?", *f.Parent.ID)
		}
		return q
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := folderSorts[f.Sort]
	if !ok {
		order = folderSorts["name"]
	}
	var rows []FolderRow
	err := base().Select(folderRowColumns).
		Order(order).Limit(f.PerPage).Offset(f.offset()).
		Scan(&rows).Error
	return rows, total, translate(err)
}

// Path returns the folder and its ancestors, outermost first.
func (r *FolderRepository) Path(ctx context.Context, brandID, id uuid.UUID) ([]models.Folder, error) {
	var path []models.Folder
	// depth stops the walk even if a cycle slipped into the data.
	err := r.db.WithContext(ctx).Raw(`
		WITH RECURSIVE up AS (
			SELECT f.*, 0 AS depth FROM folders f WHERE f.brand_id = @brand AND f.id = @id
			UNION ALL
			SELECT p.*, up.depth + 1 FROM folders p JOIN up ON p.id = up.parent_id WHERE up.depth < 1000
		)
		SELECT id, brand_id, parent_id, name, created_by, created_at, updated_at FROM up ORDER BY depth DESC`,
		sql.Named("brand", brandID), sql.Named("id", id)).
		Scan(&path).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(path) == 0 {
		return nil, ErrNotFound
	}
	return path, nil
}

// IsEmpty reports whether no folder and no file sits directly in the folder.
func (r *FolderRepository) IsEmpty(ctx context.Context, id uuid.UUID) (bool, error) {
	var busy bool
	err := r.db.WithContext(ctx).Raw(`SELECT
		EXISTS (SELECT 1 FROM folders WHERE parent_id = @id) OR
		EXISTS (SELECT 1 FROM resources WHERE folder_id = @id)`,
		sql.Named("id", id)).Scan(&busy).Error
	return !busy, translate(err)
}
