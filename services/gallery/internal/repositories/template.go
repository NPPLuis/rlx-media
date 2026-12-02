package repositories

import (
	"context"
	"sort"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
)

// TemplateRepository reads and writes templates and their tags.
type TemplateRepository struct{ db *gorm.DB }

// TemplateFilter narrows and orders a listing of templates. Zero values do
// not filter.
type TemplateFilter struct {
	Query    string // matches the title or the description, or a tag exactly
	Type     string
	Category string
	BrandID  uuid.UUID
	AuthorID uuid.UUID
	Tag      string // a normalized tag
	Sort     string // one of the keys of templateSorts
	Page
}

var templateSorts = map[string]string{
	"published_at":  "published_at ASC, id ASC",
	"-published_at": "published_at DESC, id DESC",
	"title":         "lower(title) ASC, id ASC",
	"-title":        "lower(title) DESC, id DESC",
	"likes":         "likes_count ASC, published_at ASC, id ASC",
	"-likes":        "likes_count DESC, published_at DESC, id DESC",
	"copies":        "copies_count ASC, published_at ASC, id ASC",
	"-copies":       "copies_count DESC, published_at DESC, id DESC",
}

// ValidTemplateSort reports whether sort is an accepted ordering.
func ValidTemplateSort(sort string) bool {
	_, ok := templateSorts[sort]
	return ok
}

// TagFilter narrows and orders a listing of tags.
type TagFilter struct {
	Prefix string // a normalized prefix
	Sort   string // one of the keys of tagSorts
	Page
}

var tagSorts = map[string]string{
	"name":   "tag ASC",
	"-name":  "tag DESC",
	"count":  "count ASC, tag ASC",
	"-count": "count DESC, tag ASC",
}

// ValidTagSort reports whether sort is an accepted ordering of tags.
func ValidTagSort(sort string) bool {
	_, ok := tagSorts[sort]
	return ok
}

// TagCount is a tag with the number of templates that carry it.
type TagCount struct {
	Tag   string
	Count int64
}

// listColumns leaves out the document, which can be large.
const listColumns = "id, design_id, brand_id, author_id, type, category, title, description, width, height, likes_count, copies_count, published_at, updated_at"

// Create stores the template and its tags.
func (r *TemplateRepository) Create(ctx context.Context, t *models.Template) error {
	if err := translate(r.db.WithContext(ctx).Create(t).Error); err != nil {
		return err
	}
	return r.addTags(ctx, t.ID, t.Tags)
}

// Find returns the template with its document and tags.
func (r *TemplateRepository) Find(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	return r.find(ctx, r.db.WithContext(ctx), id)
}

// FindForUpdate is Find with the row locked until the transaction ends, so
// concurrent changes of one template run one after the other.
func (r *TemplateRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	return r.find(ctx, r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}), id)
}

func (r *TemplateRepository) find(ctx context.Context, q *gorm.DB, id uuid.UUID) (*models.Template, error) {
	var t models.Template
	if err := q.First(&t, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	if err := r.loadTags(ctx, []*models.Template{&t}); err != nil {
		return nil, err
	}
	return &t, nil
}

// Exists reports whether the template exists.
func (r *TemplateRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Template{}).Where("id = ?", id).Limit(1).Count(&count).Error
	return count > 0, translate(err)
}

// IDForDesign returns the ID of the template published from the design, or
// ErrNotFound.
func (r *TemplateRepository) IDForDesign(ctx context.Context, designID uuid.UUID) (uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.Template{}).Where("design_id = ?", designID).Limit(1).Pluck("id", &ids).Error
	if err != nil {
		return uuid.Nil, translate(err)
	}
	if len(ids) == 0 {
		return uuid.Nil, ErrNotFound
	}
	return ids[0], nil
}

// Save writes the editable fields and replaces the tags.
func (r *TemplateRepository) Save(ctx context.Context, t *models.Template) error {
	err := r.db.WithContext(ctx).Model(&models.Template{}).Where("id = ?", t.ID).Updates(map[string]any{
		"category":    t.Category,
		"title":       t.Title,
		"description": t.Description,
		"width":       t.Width,
		"height":      t.Height,
		"document":    t.Document,
		"updated_at":  t.UpdatedAt,
	}).Error
	if err != nil {
		return translate(err)
	}
	if err := translate(r.db.WithContext(ctx).Delete(&models.TemplateTag{}, "template_id = ?", t.ID).Error); err != nil {
		return err
	}
	return r.addTags(ctx, t.ID, t.Tags)
}

func (r *TemplateRepository) addTags(ctx context.Context, id uuid.UUID, tags []string) error {
	if len(tags) == 0 {
		return nil
	}
	rows := make([]models.TemplateTag, len(tags))
	for i, tag := range tags {
		rows[i] = models.TemplateTag{TemplateID: id, Tag: tag}
	}
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error)
}

// loadTags fills the Tags of each template, sorted by name.
func (r *TemplateRepository) loadTags(ctx context.Context, templates []*models.Template) error {
	if len(templates) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(templates))
	for i, t := range templates {
		ids[i] = t.ID
		t.Tags = []string{}
	}
	var rows []models.TemplateTag
	if err := r.db.WithContext(ctx).Where("template_id IN ?", ids).Order("tag ASC").Find(&rows).Error; err != nil {
		return translate(err)
	}
	byID := make(map[uuid.UUID]*models.Template, len(templates))
	for _, t := range templates {
		byID[t.ID] = t
	}
	for _, row := range rows {
		t := byID[row.TemplateID]
		t.Tags = append(t.Tags, row.Tag)
	}
	return nil
}

// Delete removes the template with its tags, likes and copies.
func (r *TemplateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Template{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteForBrand removes the brand's templates and returns them, with their
// tags and without their documents.
func (r *TemplateRepository) DeleteForBrand(ctx context.Context, brandID uuid.UUID) ([]models.Template, error) {
	return r.deleteWhere(ctx, "brand_id = ?", brandID)
}

// DeleteForAuthor removes the templates the account published and returns
// them, with their tags and without their documents.
func (r *TemplateRepository) DeleteForAuthor(ctx context.Context, authorID uuid.UUID) ([]models.Template, error) {
	return r.deleteWhere(ctx, "author_id = ?", authorID)
}

func (r *TemplateRepository) deleteWhere(ctx context.Context, cond string, arg any) ([]models.Template, error) {
	var removed []models.Template
	db := r.db.WithContext(ctx)
	err := db.Model(&models.Template{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Select(listColumns).Where(cond, arg).Order("published_at ASC, id ASC").Find(&removed).Error
	if err != nil || len(removed) == 0 {
		return removed, translate(err)
	}
	ptrs := make([]*models.Template, len(removed))
	ids := make([]uuid.UUID, len(removed))
	for i := range removed {
		ptrs[i] = &removed[i]
		ids[i] = removed[i].ID
	}
	if err := r.loadTags(ctx, ptrs); err != nil {
		return nil, err
	}
	return removed, translate(db.Delete(&models.Template{}, "id IN ?", ids).Error)
}

// ClearDesign forgets the design a template was published from, once that
// design is deleted. The template stays.
func (r *TemplateRepository) ClearDesign(ctx context.Context, designID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Model(&models.Template{}).
		Where("design_id = ?", designID).Update("design_id", nil).Error)
}

// AddLikes changes the like count by delta and returns the new count.
func (r *TemplateRepository) AddLikes(ctx context.Context, id uuid.UUID, delta int) (int, error) {
	return r.addCount(ctx, id, "likes_count", delta)
}

// AddCopies changes the copy count by delta and returns the new count.
func (r *TemplateRepository) AddCopies(ctx context.Context, id uuid.UUID, delta int) (int, error) {
	return r.addCount(ctx, id, "copies_count", delta)
}

// addCount adjusts a counter column. column is one of two constants, never
// input.
func (r *TemplateRepository) addCount(ctx context.Context, id uuid.UUID, column string, delta int) (int, error) {
	var counts []int
	err := r.db.WithContext(ctx).
		Raw("UPDATE templates SET "+column+" = greatest("+column+" + ?, 0) WHERE id = ? RETURNING "+column, delta, id).
		Scan(&counts).Error
	if err != nil {
		return 0, translate(err)
	}
	if len(counts) == 0 {
		return 0, ErrNotFound
	}
	return counts[0], nil
}

// List returns one page of templates with their tags, without their
// documents.
func (r *TemplateRepository) List(ctx context.Context, f TemplateFilter) ([]models.Template, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Template{})
	if f.Query != "" {
		pattern := "%" + escapeLike(f.Query) + "%"
		q = q.Where("(title ILIKE ? OR description ILIKE ? OR EXISTS (SELECT 1 FROM template_tags tt WHERE tt.template_id = templates.id AND tt.tag = lower(?)))",
			pattern, pattern, f.Query)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.Category != "" {
		q = q.Where("category = ?", f.Category)
	}
	if f.BrandID != uuid.Nil {
		q = q.Where("brand_id = ?", f.BrandID)
	}
	if f.AuthorID != uuid.Nil {
		q = q.Where("author_id = ?", f.AuthorID)
	}
	if f.Tag != "" {
		q = q.Where("EXISTS (SELECT 1 FROM template_tags tt WHERE tt.template_id = templates.id AND tt.tag = ?)", f.Tag)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := templateSorts[f.Sort]
	if !ok {
		order = templateSorts["-published_at"]
	}
	var templates []models.Template
	if err := q.Select(listColumns).Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&templates).Error; err != nil {
		return nil, 0, translate(err)
	}
	ptrs := make([]*models.Template, len(templates))
	for i := range templates {
		ptrs[i] = &templates[i]
	}
	return templates, total, r.loadTags(ctx, ptrs)
}

// CategoryCounts returns how many templates each category holds. Categories
// without templates are missing from the map.
func (r *TemplateRepository) CategoryCounts(ctx context.Context) (map[string]int64, error) {
	var rows []struct {
		Category string
		Count    int64
	}
	err := r.db.WithContext(ctx).Model(&models.Template{}).
		Select("category, count(*) AS count").Group("category").Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Category] = row.Count
	}
	return counts, nil
}

// Tags returns one page of the tags in use with their counts.
func (r *TemplateRepository) Tags(ctx context.Context, f TagFilter) ([]TagCount, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.TemplateTag{})
	if f.Prefix != "" {
		q = q.Where("tag LIKE ?", escapeLike(f.Prefix)+"%")
	}
	var total int64
	if err := q.Distinct("tag").Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := tagSorts[f.Sort]
	if !ok {
		order = tagSorts["-count"]
	}
	var tags []TagCount
	err := q.Select("tag, count(*) AS count").Group("tag").Order(order).
		Limit(f.PerPage).Offset(f.offset()).Scan(&tags).Error
	return tags, total, translate(err)
}

// LikeRepository reads and writes likes.
type LikeRepository struct{ db *gorm.DB }

// Add records the like. It reports false when the member already liked the
// template.
func (r *LikeRepository) Add(ctx context.Context, like *models.TemplateLike) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(like)
	return res.RowsAffected == 1, translate(res.Error)
}

// Remove deletes the like. It reports false when there was none.
func (r *LikeRepository) Remove(ctx context.Context, templateID, userID uuid.UUID) (bool, error) {
	res := r.db.WithContext(ctx).Delete(&models.TemplateLike{}, "template_id = ? AND user_id = ?", templateID, userID)
	return res.RowsAffected == 1, translate(res.Error)
}

// LikedAmong returns which of the templates the member likes.
func (r *LikeRepository) LikedAmong(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	liked := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return liked, nil
	}
	var found []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.TemplateLike{}).
		Where("user_id = ? AND template_id IN ?", userID, ids).Pluck("template_id", &found).Error
	for _, id := range found {
		liked[id] = true
	}
	return liked, translate(err)
}

// DeleteForUser removes every like of the account and returns the liked
// templates' IDs, sorted so that concurrent callers lock rows in one order.
func (r *LikeRepository) DeleteForUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).
		Raw("DELETE FROM template_likes WHERE user_id = ? RETURNING template_id", userID).
		Scan(&ids).Error
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	return ids, translate(err)
}

// CopyRepository records designs made from templates.
type CopyRepository struct{ db *gorm.DB }

// Add records the copy. It reports false when the design was already
// recorded.
func (r *CopyRepository) Add(ctx context.Context, c *models.TemplateCopy) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(c)
	return res.RowsAffected == 1, translate(res.Error)
}
