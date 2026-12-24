package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
	// maxDescriptionBytes caps a brand description document.
	maxDescriptionBytes = 512 << 10
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
			return strings.TrimSpace(fl.Field().String()) != ""
		})
		v.RegisterValidation("hexcolor6", func(fl validator.FieldLevel) bool {
			return hexColor.MatchString(fl.Field().String())
		})
		v.RegisterValidation("jsonarray", func(fl validator.FieldLevel) bool {
			return validDescription(fl.Field().Bytes())
		})
	}
}

// validDescription accepts a JSON array of at most maxDescriptionBytes. The
// blocks inside are the editor's business; the service stores them as sent.
func validDescription(raw []byte) bool {
	if len(raw) > maxDescriptionBytes || !json.Valid(raw) {
		return false
	}
	return bytes.HasPrefix(bytes.TrimLeft(raw, " \t\r\n"), []byte("["))
}

type colorInput struct {
	Name string `json:"name" binding:"required,notblank,max=40"`
	Hex  string `json:"hex" binding:"required,hexcolor6"`
}

type createBrandRequest struct {
	Name             string       `json:"name" binding:"required,notblank,max=100"`
	ShortDescription string       `json:"short_description" binding:"max=280"`
	Colors           []colorInput `json:"colors" binding:"omitempty,max=12,dive"`
}

type updateBrandRequest struct {
	Name             *string          `json:"name" binding:"omitnil,notblank,max=100"`
	ShortDescription *string          `json:"short_description" binding:"omitnil,max=280"`
	Description      *json.RawMessage `json:"description" binding:"omitnil,jsonarray"`
	Colors           *[]colorInput    `json:"colors" binding:"omitnil,max=12,dive"`
	Fonts            *[]fontInput     `json:"fonts" binding:"omitnil,max=24,dive"`
}

type fontInput struct {
	Name       string    `json:"name" binding:"required,notblank,max=60"`
	Weight     *int      `json:"weight" binding:"required,oneof=0 100 200 300 400 500 600 700 800 900"`
	ResourceID uuid.UUID `json:"resource_id" binding:"required"`
}

// fontConflicts reports fonts that repeat a family's weight or file, which
// the editors could not tell apart. A variable font (weight 0) covers every
// weight, so its family takes no other file.
func fontConflicts(fonts []fontInput) map[string]string {
	fields := map[string]string{}
	type family struct {
		weights  map[int]bool
		variable bool
	}
	families := map[string]*family{}
	files := map[uuid.UUID]bool{}
	for i, f := range fonts {
		key := strings.ToLower(strings.TrimSpace(f.Name))
		fam := families[key]
		if fam == nil {
			fam = &family{weights: map[int]bool{}}
			families[key] = fam
		}
		weight := *f.Weight
		switch {
		case files[f.ResourceID]:
			fields[fmt.Sprintf("fonts[%d].resource_id", i)] = "is already used by another font"
		case fam.variable || (weight == 0 && len(fam.weights) > 0):
			fields[fmt.Sprintf("fonts[%d].weight", i)] = "a variable font is the only file of its family"
		case fam.weights[weight]:
			fields[fmt.Sprintf("fonts[%d].weight", i)] = "another file of this font has this weight"
		}
		files[f.ResourceID] = true
		fam.weights[weight] = true
		if weight == 0 {
			fam.variable = true
		}
	}
	return fields
}

func toFonts(in []fontInput) models.Fonts {
	out := make(models.Fonts, len(in))
	for i, f := range in {
		out[i] = models.Font{Name: f.Name, Weight: *f.Weight, ResourceID: f.ResourceID}
	}
	return out
}

func toColors(in []colorInput) models.Colors {
	out := make(models.Colors, len(in))
	for i, c := range in {
		out[i] = models.Color{Name: c.Name, Hex: c.Hex}
	}
	return out
}

func (h *Handler) stats(c *gin.Context) {
	stats, err := h.brands.Stats(c.Request.Context(), caller(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, statsView{
		Brands:        stats.Brands,
		Resources:     stats.Resources,
		StorageBytes:  stats.StorageBytes,
		Collaborators: stats.Collaborators,
	})
}

func (h *Handler) listBrands(c *gin.Context) {
	filter := repositories.BrandFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Sort:  c.DefaultQuery("sort", "-updated_at"),
	}
	if !repositories.ValidBrandSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, created_at, updated_at, optionally prefixed with - for descending")
		return
	}
	var ok bool
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	rows, total, err := h.brands.List(c.Request.Context(), caller(c), filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]brandSummary, len(rows))
	for i := range rows {
		data[i] = newBrandSummary(&rows[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) createBrand(c *gin.Context) {
	var req createBrandRequest
	if !bind(c, &req) {
		return
	}
	brand, err := h.brands.Create(c.Request.Context(), caller(c), req.Name, req.ShortDescription, toColors(req.Colors))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newBrandView(brand))
}

func (h *Handler) getBrand(c *gin.Context) {
	id, ok := brandIDParam(c)
	if !ok {
		return
	}
	brand, err := h.brands.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newBrandView(brand))
}

func (h *Handler) updateBrand(c *gin.Context) {
	id, ok := brandIDParam(c)
	if !ok {
		return
	}
	var req updateBrandRequest
	if !bind(c, &req) {
		return
	}
	update := services.BrandUpdate{Name: req.Name, ShortDescription: req.ShortDescription, Description: req.Description}
	if req.Colors != nil {
		colors := toColors(*req.Colors)
		update.Colors = &colors
	}
	if req.Fonts != nil {
		if fields := fontConflicts(*req.Fonts); len(fields) > 0 {
			respondInvalid(c, fields)
			return
		}
		fonts := toFonts(*req.Fonts)
		update.Fonts = &fonts
	}
	brand, err := h.brands.Update(c.Request.Context(), caller(c), id, update)
	var notAFont *services.FontFileError
	if errors.As(err, &notAFont) {
		respondInvalid(c, map[string]string{fmt.Sprintf("fonts[%d].resource_id", notAFont.Index): "must be a TTF, OTF, WOFF or WOFF2 file in the brand's files"})
		return
	}
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newBrandView(brand))
}

func (h *Handler) deleteBrand(c *gin.Context) {
	id, ok := brandIDParam(c)
	if !ok {
		return
	}
	if err := h.brands.Delete(c.Request.Context(), caller(c), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getLogo(c *gin.Context) {
	id, ok := brandIDParam(c)
	if !ok {
		return
	}
	file, contentType, err := h.brands.OpenLogo(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		fail(c, err)
		return
	}
	c.DataFromReader(http.StatusOK, info.Size(), contentType, file, map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": fileCSP,
		"Cache-Control":           "private, no-cache",
	})
}

func (h *Handler) setLogo(c *gin.Context) {
	id, ok := brandIDParam(c)
	if !ok {
		return
	}
	content, _, ok := h.filePart(c, h.maxLogoBytes)
	if !ok {
		return
	}
	brand, err := h.brands.SetLogo(c.Request.Context(), caller(c), id, content)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newBrandView(brand))
}

func (h *Handler) removeLogo(c *gin.Context) {
	id, ok := brandIDParam(c)
	if !ok {
		return
	}
	brand, err := h.brands.RemoveLogo(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newBrandView(brand))
}

// fileCSP stops a served file, such as an SVG with a script inside, from
// running anything if a browser opens it directly.
const fileCSP = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

// multipartOverhead is room for the multipart boundaries and headers on top
// of the file itself.
const multipartOverhead = 64 << 10

// filePart streams the multipart field "file" without buffering the whole
// upload. It writes the error response and returns false when there is no
// such field.
func (h *Handler) filePart(c *gin.Context, limit int64) (io.Reader, string, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+multipartOverhead)
	reader, err := c.Request.MultipartReader()
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", "the request must be multipart/form-data with a file field")
		return nil, "", false
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			respondInvalid(c, map[string]string{"file": "is required"})
			return nil, "", false
		}
		if err != nil {
			if isTooLarge(err) {
				fail(c, services.ErrFileTooLarge)
			} else {
				respondError(c, http.StatusBadRequest, "invalid_body", "the request must be multipart/form-data with a file field")
			}
			return nil, "", false
		}
		if part.FormName() == "file" && part.FileName() != "" {
			return part, part.FileName(), true
		}
	}
}

func isTooLarge(err error) bool {
	var tooBig *http.MaxBytesError
	return errors.As(err, &tooBig)
}

func brandIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, services.ErrBrandNotFound)
		return uuid.Nil, false
	}
	return id, true
}

// pageQuery reads page and per_page.
func pageQuery(c *gin.Context) (repositories.Page, bool) {
	p := repositories.Page{Page: 1, PerPage: defaultPerPage}
	var ok bool
	if p.Page, ok = positiveQuery(c, "page", p.Page, 1<<20); !ok {
		return p, false
	}
	if p.PerPage, ok = positiveQuery(c, "per_page", p.PerPage, maxPerPage); !ok {
		return p, false
	}
	return p, true
}

func positiveQuery(c *gin.Context, key string, fallback, max int) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		respondError(c, http.StatusBadRequest, "invalid_query", key+" must be a whole number between 1 and "+strconv.Itoa(max))
		return 0, false
	}
	return n, true
}
