package repositories

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// ResourceRepository reads and writes the files of a brand.
type ResourceRepository struct{ db *gorm.DB }

// ResourceRow is a resource with the uploader's name, empty when the
// account is unknown, and its tags in alphabetical order.
type ResourceRow struct {
	models.Resource `gorm:"embedded"`
	UploaderName    string
	Tags            []string `gorm:"-"`
}

// FolderScope selects which folder a listing looks in.
type FolderScope struct {
	// All lists files in every folder; ID is then ignored.
	All bool
	// ID is the folder to list; nil lists the files at the top of the library.
	ID *uuid.UUID
}

// ResourceFilter narrows and orders a resource listing.
type ResourceFilter struct {
	Query    string      // matches the file name, case-insensitive
	Folder   FolderScope // the zero value lists the top of the library
	Kind     string      // one of Kinds, or empty for every kind
	Tag      string      // a normalized tag, or empty
	Uploader *uuid.UUID  // only files this account uploaded
	Sort     string      // one of the keys of resourceSorts
	Page
}

// Kinds of file, judged from the content type. A file that matches none of
// the prefixes is "other".
const (
	KindImage    = "image"
	KindVideo    = "video"
	KindAudio    = "audio"
	KindDocument = "document"
	KindOther    = "other"
)

// Kinds lists every kind a listing can filter by.
var Kinds = []string{KindImage, KindVideo, KindAudio, KindDocument, KindOther}

// kindPrefixes are content type prefixes per kind. The same table drives the
// SQL filter and ResourceKind, so a listing and a resource view agree.
var kindPrefixes = []struct {
	kind     string
	prefixes []string
}{
	{KindImage, []string{"image/"}},
	{KindVideo, []string{"video/"}},
	// Ogg is sniffed as application/ogg and almost always holds sound.
	{KindAudio, []string{"audio/", "application/ogg"}},
	{KindDocument, []string{
		"text/",
		"application/pdf",
		"application/rtf",
		"application/msword",
		"application/vnd.ms-excel",
		"application/vnd.ms-powerpoint",
		"application/vnd.openxmlformats-officedocument.",
		"application/vnd.oasis.opendocument.",
	}},
}

// ResourceKind names the kind of a file with this content type.
func ResourceKind(contentType string) string {
	ct := strings.ToLower(contentType)
	for _, k := range kindPrefixes {
		for _, p := range k.prefixes {
			if strings.HasPrefix(ct, p) {
				return k.kind
			}
		}
	}
	return KindOther
}

// ValidKind reports whether kind is one a listing accepts.
func ValidKind(kind string) bool {
	for _, k := range Kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// kindCondition returns a WHERE condition on r.content_type with its
// arguments. Only the constant prefixes above reach the SQL text.
func kindCondition(kind string) (string, []any) {
	var all []string
	var allArgs []any
	for _, k := range kindPrefixes {
		var parts []string
		var args []any
		for _, p := range k.prefixes {
			parts = append(parts, "lower(r.content_type) LIKE ?")
			args = append(args, escapeLike(p)+"%")
		}
		cond := "(" + strings.Join(parts, " OR ") + ")"
		if k.kind == kind {
			return cond, args
		}
		all = append(all, cond)
		allArgs = append(allArgs, args...)
	}
	return "NOT (" + strings.Join(all, " OR ") + ")", allArgs
}

var resourceSorts = map[string]string{
	"name":        "lower(r.name) ASC, r.id ASC",
	"-name":       "lower(r.name) DESC, r.id DESC",
	"created_at":  "r.created_at ASC, r.id ASC",
	"-created_at": "r.created_at DESC, r.id DESC",
	"size":        "r.size_bytes ASC, r.id ASC",
	"-size":       "r.size_bytes DESC, r.id DESC",
}

// ValidResourceSort reports whether sort is an accepted ordering.
func ValidResourceSort(sort string) bool {
	_, ok := resourceSorts[sort]
	return ok
}

func (r *ResourceRepository) Create(ctx context.Context, resource *models.Resource) error {
	return translate(r.db.WithContext(ctx).Create(resource).Error)
}

// Save writes every column of the resource.
func (r *ResourceRepository) Save(ctx context.Context, resource *models.Resource) error {
	return translate(r.db.WithContext(ctx).Save(resource).Error)
}

// Find returns a resource of the brand.
func (r *ResourceRepository) Find(ctx context.Context, brandID, id uuid.UUID) (*models.Resource, error) {
	var resource models.Resource
	err := r.db.WithContext(ctx).First(&resource, "brand_id = ? AND id = ?", brandID, id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &resource, nil
}

// FindMany returns the resources of the brand among ids. Unknown IDs and
// files of other brands are left out.
func (r *ResourceRepository) FindMany(ctx context.Context, brandID uuid.UUID, ids []uuid.UUID) ([]models.Resource, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var resources []models.Resource
	err := r.db.WithContext(ctx).Where("brand_id = ? AND id IN ?", brandID, ids).Find(&resources).Error
	return resources, translate(err)
}

// FindRow returns a resource of the brand with the uploader's name.
func (r *ResourceRepository) FindRow(ctx context.Context, brandID, id uuid.UUID) (*ResourceRow, error) {
	var rows []ResourceRow
	err := r.rows(ctx).Where("r.brand_id = ? AND r.id = ?", brandID, id).Limit(1).Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	if err := r.attachTags(ctx, rows); err != nil {
		return nil, err
	}
	return &rows[0], nil
}

func (r *ResourceRepository) Delete(ctx context.Context, brandID, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Resource{}, "brand_id = ? AND id = ?", brandID, id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns one page of a brand's resources and the total matching.
func (r *ResourceRepository) List(ctx context.Context, brandID uuid.UUID, f ResourceFilter) ([]ResourceRow, int64, error) {
	base := func() *gorm.DB {
		q := r.db.WithContext(ctx).Table("resources AS r").Where("r.brand_id = ?", brandID)
		if f.Query != "" {
			q = q.Where("r.name ILIKE ?", "%"+escapeLike(f.Query)+"%")
		}
		switch {
		case f.Folder.All:
		case f.Folder.ID == nil:
			q = q.Where("r.folder_id IS NULL")
		default:
			q = q.Where("r.folder_id = ?", *f.Folder.ID)
		}
		if f.Kind != "" {
			cond, args := kindCondition(f.Kind)
			q = q.Where(cond, args...)
		}
		if f.Tag != "" {
			q = q.Where("EXISTS (SELECT 1 FROM resource_tags t WHERE t.resource_id = r.id AND t.tag = ?)", f.Tag)
		}
		if f.Uploader != nil {
			q = q.Where("r.uploaded_by = ?", *f.Uploader)
		}
		return q
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := resourceSorts[f.Sort]
	if !ok {
		order = resourceSorts["-created_at"]
	}
	var rows []ResourceRow
	err := base().
		Select("r.*, coalesce(u.name, '') AS uploader_name").
		Joins("LEFT JOIN users u ON u.id = r.uploaded_by").
		Order(order).Limit(f.PerPage).Offset(f.offset()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, translate(err)
	}
	if err := r.attachTags(ctx, rows); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// attachTags fills the Tags of each row with one query.
func (r *ResourceRepository) attachTags(ctx context.Context, rows []ResourceRow) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
		rows[i].Tags = []string{}
	}
	var tags []models.ResourceTag
	err := r.db.WithContext(ctx).Where("resource_id IN ?", ids).Order("tag ASC").Find(&tags).Error
	if err != nil {
		return translate(err)
	}
	byID := make(map[uuid.UUID][]string, len(rows))
	for _, t := range tags {
		byID[t.ResourceID] = append(byID[t.ResourceID], t.Tag)
	}
	for i := range rows {
		if t, ok := byID[rows[i].ID]; ok {
			rows[i].Tags = t
		}
	}
	return nil
}

// Tags returns the tags of one resource in alphabetical order.
func (r *ResourceRepository) Tags(ctx context.Context, resourceID uuid.UUID) ([]string, error) {
	tags := []string{}
	err := r.db.WithContext(ctx).Model(&models.ResourceTag{}).
		Where("resource_id = ?", resourceID).Order("tag ASC").Pluck("tag", &tags).Error
	return tags, translate(err)
}

// AddTag tags a resource. A tag it already has returns ErrDuplicate.
func (r *ResourceRepository) AddTag(ctx context.Context, tag *models.ResourceTag) error {
	return translate(r.db.WithContext(ctx).Create(tag).Error)
}

// RemoveTag removes a tag from a resource.
func (r *ResourceRepository) RemoveTag(ctx context.Context, resourceID uuid.UUID, tag string) error {
	res := r.db.WithContext(ctx).Delete(&models.ResourceTag{}, "resource_id = ? AND tag = ?", resourceID, tag)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// TagCount is a tag of a brand and the number of files carrying it.
type TagCount struct {
	Tag   string
	Count int64
}

// TagFilter narrows and orders a tag listing.
type TagFilter struct {
	Query string // the start of the tag
	Sort  string // one of the keys of tagSorts
	Page
}

var tagSorts = map[string]string{
	"name":   "tag ASC",
	"-name":  "tag DESC",
	"count":  "count(*) ASC, tag ASC",
	"-count": "count(*) DESC, tag ASC",
}

// ValidTagSort reports whether sort is an accepted ordering.
func ValidTagSort(sort string) bool {
	_, ok := tagSorts[sort]
	return ok
}

// ListTags returns one page of the brand's tags with their counts and the
// total number of distinct tags matching.
func (r *ResourceRepository) ListTags(ctx context.Context, brandID uuid.UUID, f TagFilter) ([]TagCount, int64, error) {
	base := func() *gorm.DB {
		q := r.db.WithContext(ctx).Table("resource_tags").Where("brand_id = ?", brandID)
		if f.Query != "" {
			q = q.Where("tag LIKE ?", escapeLike(f.Query)+"%")
		}
		return q
	}
	var total int64
	if err := base().Distinct("tag").Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := tagSorts[f.Sort]
	if !ok {
		order = tagSorts["name"]
	}
	var out []TagCount
	err := base().Select("tag, count(*) AS count").Group("tag").
		Order(order).Limit(f.PerPage).Offset(f.offset()).
		Scan(&out).Error
	return out, total, translate(err)
}

// CountTags returns how many tags a resource has.
func (r *ResourceRepository) CountTags(ctx context.Context, resourceID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.ResourceTag{}).Where("resource_id = ?", resourceID).Count(&n).Error
	return n, translate(err)
}

// StorageKeys returns the keys of every stored file of the brands' resources:
// the files themselves and their thumbnails.
func (r *ResourceRepository) StorageKeys(ctx context.Context, brandIDs ...uuid.UUID) ([]string, error) {
	if len(brandIDs) == 0 {
		return nil, nil
	}
	var rows []struct {
		StorageKey   string
		ThumbnailKey *string
	}
	err := r.db.WithContext(ctx).Model(&models.Resource{}).
		Select("storage_key, thumbnail_key").
		Where("brand_id IN ?", brandIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	var keys []string
	for _, row := range rows {
		keys = append(keys, row.StorageKey)
		if row.ThumbnailKey != nil {
			keys = append(keys, *row.ThumbnailKey)
		}
	}
	return keys, nil
}

// Unprobed returns up to limit files, in ID order after the given ID, that
// FFprobe has not described: raster images without a size and video or sound
// without a length. Files uploaded before the service probed media are like
// this, and so are images FFprobe could not read.
func (r *ResourceRepository) Unprobed(ctx context.Context, after uuid.UUID, limit int) ([]models.Resource, error) {
	image, imageArgs := kindCondition(KindImage)
	video, videoArgs := kindCondition(KindVideo)
	audio, audioArgs := kindCondition(KindAudio)
	cond := "((" + image + ") AND lower(r.content_type) NOT LIKE 'image/svg+xml%' AND r.width IS NULL)" +
		" OR ((" + video + " OR " + audio + ") AND r.duration_ms IS NULL)"
	args := append(append(imageArgs, videoArgs...), audioArgs...)
	var resources []models.Resource
	err := r.db.WithContext(ctx).Table("resources AS r").Select("r.*").
		Where("r.id > ?", after).
		Where(cond, args...).
		Order("r.id ASC").Limit(limit).
		Find(&resources).Error
	return resources, translate(err)
}

func (r *ResourceRepository) rows(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("resources AS r").
		Select("r.*, coalesce(u.name, '') AS uploader_name").
		Joins("LEFT JOIN users u ON u.id = r.uploaded_by")
}
