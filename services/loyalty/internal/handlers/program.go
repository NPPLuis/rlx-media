package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

// programRequest is the whole program. PUT replaces what is stored with it.
type programRequest struct {
	// Version is the version the client last read. A program is created
	// without one.
	Version     int     `json:"version" binding:"min=0"`
	Status      string  `json:"status" binding:"required,oneof=draft active paused"`
	Name        string  `json:"name" binding:"required,notblank,oneline,max=60"`
	DisplayName *string `json:"display_name" binding:"omitnil,notblank,oneline,max=60"`
	Reward      string  `json:"reward" binding:"required,notblank,oneline,max=80"`
	// StampsRequired is how many stamps earn the reward.
	StampsRequired int `json:"stamps_required" binding:"required,min=3,max=12"`
	// DailyLimit null means no limit, which is not the same as leaving it
	// out.
	DailyLimit *int         `json:"daily_limit" binding:"omitnil,min=1,max=10"`
	Timezone   string       `json:"timezone" binding:"required,max=64,timezone"`
	Locale     string       `json:"locale" binding:"required,oneof=ro en"`
	Style      models.Style `json:"style"`
	Texts      models.Texts `json:"texts"`
}

// newProgramRequest holds the values of the fields a client can leave out.
func newProgramRequest() programRequest {
	onePerDay := 1
	return programRequest{DailyLimit: &onePerDay, Timezone: "Europe/Bucharest", Locale: "ro"}
}

type programView struct {
	ID             uuid.UUID    `json:"id"`
	BrandID        uuid.UUID    `json:"brand_id"`
	Slug           string       `json:"slug"`
	Status         string       `json:"status"`
	Name           string       `json:"name"`
	DisplayName    *string      `json:"display_name"`
	Reward         string       `json:"reward"`
	StampsRequired int          `json:"stamps_required"`
	DailyLimit     *int         `json:"daily_limit"`
	Timezone       string       `json:"timezone"`
	Locale         string       `json:"locale"`
	Style          models.Style `json:"style"`
	Texts          models.Texts `json:"texts"`
	Images         imagesView   `json:"images"`
	// BackgroundDesign is where the background image was made from.
	BackgroundDesign *designView `json:"background_design"`
	// JoinURL is where customers get a card, the address on the posters.
	JoinURL       string    `json:"join_url"`
	DesignVersion int       `json:"design_version"`
	Version       int       `json:"version"`
	CreatedBy     uuid.UUID `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// imagesView says which images the brand gave its card.
type imagesView struct {
	Logo       bool `json:"logo"`
	Stamp      bool `json:"stamp"`
	Empty      bool `json:"empty"`
	Background bool `json:"background"`
}

// designView is a design and the version it had when it was used.
type designView struct {
	ID      uuid.UUID `json:"id"`
	Version int       `json:"version"`
}

func (h *Handler) newProgramView(p *models.Program) programView {
	view := programView{
		ID:             p.ID,
		BrandID:        p.BrandID,
		Slug:           p.Slug,
		Status:         p.Status,
		Name:           p.Name,
		DisplayName:    p.DisplayName,
		Reward:         p.Reward,
		StampsRequired: p.StampsRequired,
		DailyLimit:     p.DailyLimit,
		Timezone:       p.Timezone,
		Locale:         p.Locale,
		Style:          p.Style,
		Texts:          p.Texts,
		Images: imagesView{
			Logo: p.LogoKey != nil, Stamp: p.StampKey != nil, Empty: p.EmptyKey != nil, Background: p.BackgroundKey != nil,
		},
		JoinURL:       h.addresses.Join(p.Slug),
		DesignVersion: p.DesignVersion,
		Version:       p.Version,
		CreatedBy:     p.CreatedBy,
		CreatedAt:     p.CreatedAt.UTC(),
		UpdatedAt:     p.UpdatedAt.UTC(),
	}
	if p.BackgroundDesignID != nil {
		view.BackgroundDesign = &designView{ID: *p.BackgroundDesignID, Version: *p.BackgroundDesignVersion}
	}
	return view
}

type statsView struct {
	Cards int64 `json:"cards"`
	// CardsInRound have at least one stamp, so a change of the program's
	// rules reaches them only after their next reward.
	CardsInRound   int64 `json:"cards_in_round"`
	Stamps         int64 `json:"stamps"`
	RewardsEarned  int64 `json:"rewards_earned"`
	RewardsClaimed int64 `json:"rewards_claimed"`
}

func (h *Handler) getProgram(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	program, err := h.programs.Get(c.Request.Context(), caller(c), brandID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.newProgramView(program))
}

func (h *Handler) saveProgram(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	req := newProgramRequest()
	if !bind(c, &req) {
		return
	}
	program, created, err := h.programs.Save(c.Request.Context(), caller(c), brandID, services.ProgramInput{
		Version:        req.Version,
		Status:         req.Status,
		Name:           req.Name,
		DisplayName:    req.DisplayName,
		Reward:         req.Reward,
		StampsRequired: req.StampsRequired,
		DailyLimit:     req.DailyLimit,
		Timezone:       req.Timezone,
		Locale:         req.Locale,
		Style:          req.Style,
		Texts:          req.Texts,
	})
	if err != nil {
		fail(c, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, h.newProgramView(program))
}

func (h *Handler) deleteProgram(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	version, ok := versionQuery(c)
	if !ok {
		return
	}
	if err := h.programs.Delete(c.Request.Context(), caller(c), brandID, version); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getStats(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	stats, err := h.programs.Stats(c.Request.Context(), caller(c), brandID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, statsView(*stats))
}
