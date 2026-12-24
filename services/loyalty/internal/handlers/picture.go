package handlers

import (
	"errors"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

const (
	// multipartOverhead is room for the multipart boundaries and the fields on
	// top of the images themselves.
	multipartOverhead = 64 << 10
	maxImageBody      = services.MaxImageBytes + multipartOverhead
	// A band shows at most the stamp, the empty place and the background, or
	// the logo as the stamp.
	maxPreviewBody = 3*services.MaxImageBytes + multipartOverhead
)

var imageKinds = []string{models.ImageLogo, models.ImageStamp, models.ImageEmpty, models.ImageBackground}

// previewRequest is a band to draw, in the "drawing" field of the form.
type previewRequest struct {
	Band           string       `json:"band" binding:"required,oneof=google apple"`
	Stamps         int          `json:"stamps" binding:"min=0,ltefield=StampsRequired"`
	StampsRequired int          `json:"stamps_required" binding:"required,min=3,max=12"`
	Style          models.Style `json:"style"`
}

// imageParam reads the kind of an image and the version of the program the
// client last saw.
func imageParam(c *gin.Context) (brandID uuid.UUID, kind string, version int, ok bool) {
	if brandID, kind, ok = imageKindParam(c); !ok {
		return
	}
	version, ok = versionQuery(c)
	return
}

// versionQuery reads the version of the program that the client last saw.
func versionQuery(c *gin.Context) (version int, ok bool) {
	if version, ok = positiveQuery(c, "version", 0, 1<<30); ok && version == 0 {
		respondError(c, http.StatusBadRequest, "invalid_query", "version must be the version of the program you last read")
		ok = false
	}
	return
}

func imageKindParam(c *gin.Context) (uuid.UUID, string, bool) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return uuid.Nil, "", false
	}
	kind := c.Param("kind")
	if !slices.Contains(imageKinds, kind) {
		fail(c, services.ErrImageNotFound)
		return uuid.Nil, "", false
	}
	return brandID, kind, true
}

// designQuery reads where a background was made from: a design and its
// version, both or neither.
func designQuery(c *gin.Context, kind string) (*services.Design, bool) {
	raw, rawVersion := c.Query("design_id"), c.Query("design_version")
	if raw == "" && rawVersion == "" {
		return nil, true
	}
	id, err := uuid.Parse(raw)
	version, versionErr := strconv.Atoi(rawVersion)
	if err != nil || versionErr != nil || version < 1 || version > 1<<30 || kind != models.ImageBackground {
		respondError(c, http.StatusBadRequest, "invalid_query", "design_id and design_version must name the design a background was made from")
		return nil, false
	}
	return &services.Design{ID: id, Version: version}, true
}

func (h *Handler) setImage(c *gin.Context) {
	brandID, kind, version, ok := imageParam(c)
	if !ok {
		return
	}
	design, ok := designQuery(c, kind)
	if !ok {
		return
	}
	program, err := h.pictures.SetImage(c.Request.Context(), caller(c), brandID, kind, version, &filePart{request: c.Request}, design)
	if err != nil {
		failUpload(c, "file", err)
		return
	}
	c.JSON(http.StatusOK, h.newProgramView(program))
}

func (h *Handler) removeImage(c *gin.Context) {
	brandID, kind, version, ok := imageParam(c)
	if !ok {
		return
	}
	program, err := h.pictures.RemoveImage(c.Request.Context(), caller(c), brandID, kind, version)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.newProgramView(program))
}

func (h *Handler) getImage(c *gin.Context) {
	brandID, kind, ok := imageKindParam(c)
	if !ok {
		return
	}
	data, err := h.pictures.Image(c.Request.Context(), caller(c), brandID, kind)
	if err != nil {
		fail(c, err)
		return
	}
	respondPNG(c, data, "private, no-cache")
}

func (h *Handler) previewBand(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	// Before the images are read: they can be large.
	if err := h.pictures.MayEdit(c.Request.Context(), caller(c), brandID); err != nil {
		fail(c, err)
		return
	}
	form, err := c.Request.MultipartReader()
	if err != nil {
		failUpload(c, "", errNotAForm)
		return
	}
	req, images, field, err := readPreview(form)
	if err != nil {
		failUpload(c, field, err)
		return
	}
	data, err := h.pictures.Preview(c.Request.Context(), caller(c), brandID, services.Preview{
		Style: req.Style, Google: req.Band == "google", Stamps: req.Stamps, StampsRequired: req.StampsRequired, Images: images,
	})
	if err != nil {
		fail(c, err)
		return
	}
	respondPNG(c, data, "no-store")
}

// readPreview reads the form of a preview: the drawing, and the images that
// are not saved. An empty field is an image that was taken away. With an error
// comes the name of the field it is about.
func readPreview(form *multipart.Reader) (*previewRequest, map[string]image.Image, string, error) {
	var req *previewRequest
	images := map[string]image.Image{}
	for {
		part, err := form.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, "", formErr(err)
		}
		switch name := part.FormName(); {
		case name == "drawing":
			raw, err := io.ReadAll(io.LimitReader(formContent{part}, maxBodyBytes))
			if err != nil {
				return nil, nil, "", err
			}
			req = &previewRequest{}
			if err := binding.JSON.BindBody(raw, req); err != nil {
				return nil, nil, "", unboundError{err}
			}
		case slices.Contains(imageKinds, name) && part.FileName() == "":
			images[name] = nil
		case slices.Contains(imageKinds, name):
			if images[name], err = services.ReadImage(formContent{part}); err != nil {
				return nil, nil, name, err
			}
		}
	}
	if req == nil {
		return nil, nil, "drawing", errMissingPart
	}
	return req, images, "", nil
}

func (h *Handler) getPicture(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	data, err := h.pictures.Picture(c.Request.Context(), caller(c), brandID, c.Param("name"))
	if err != nil {
		fail(c, err)
		return
	}
	respondPNG(c, data, "private, no-cache")
}

func (h *Handler) getPublicPicture(c *gin.Context) {
	slug, ok := slugParam(c)
	if !ok {
		return
	}
	version, err := strconv.Atoi(c.Param("version"))
	if err != nil || version < 1 {
		fail(c, services.ErrPictureNotFound)
		return
	}
	picture, err := h.pictures.Public(c.Request.Context(), slug, version, c.Param("name"))
	if err != nil {
		fail(c, err)
		return
	}
	cache := "no-cache"
	if picture.Lasting {
		cache = "public, max-age=31536000, immutable"
	}
	respondPNG(c, picture.PNG, cache)
}

func respondPNG(c *gin.Context, data []byte, cache string) {
	c.Header("Cache-Control", cache)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "image/png", data)
}

var (
	errNotAForm    = errors.New("the request is not multipart/form-data")
	errMissingPart = errors.New("a field is missing")
)

// unboundError is what is wrong with the JSON in a form.
type unboundError struct{ error }

// formContent reads a field of a form. What fails while it is read is wrong
// with the request, not with the service.
type formContent struct{ io.Reader }

func (f formContent) Read(p []byte) (int, error) {
	n, err := f.Reader.Read(p)
	if err != nil && err != io.EOF {
		err = formErr(err)
	}
	return n, err
}

// filePart reads the "file" field of a form. It is found when it is first
// read, so nothing is read for a caller who is refused before that.
type filePart struct {
	request *http.Request
	content io.Reader
}

func (f *filePart) Read(p []byte) (int, error) {
	if f.content == nil {
		form, err := f.request.MultipartReader()
		if err != nil {
			return 0, errNotAForm
		}
		for f.content == nil {
			part, err := form.NextPart()
			if err == io.EOF {
				return 0, errMissingPart
			}
			if err != nil {
				return 0, formErr(err)
			}
			if part.FormName() == "file" && part.FileName() != "" {
				f.content = formContent{part}
			}
		}
	}
	return f.content.Read(p)
}

// formErr tells a form that is too large from one that is broken.
func formErr(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return services.ErrImageTooLarge
	}
	return errNotAForm
}

// failUpload answers a request with images that failed. field is the one the
// error is about.
func failUpload(c *gin.Context, field string, err error) {
	var unbound unboundError
	switch {
	case errors.As(err, &unbound):
		respondUnbound(c, unbound.error)
	case errors.Is(err, errNotAForm):
		respondError(c, http.StatusBadRequest, "invalid_body", "the request must be multipart/form-data with the documented fields")
	case errors.Is(err, errMissingPart):
		respondInvalid(c, map[string]string{field: "is required"})
	case errors.Is(err, services.ErrNotPNG):
		respondInvalid(c, map[string]string{field: "must be a PNG image"})
	default:
		fail(c, err)
	}
}
