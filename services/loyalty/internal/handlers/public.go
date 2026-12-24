package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

type joinRequest struct {
	FirstName string `json:"first_name" binding:"required,max=40,firstname"`
	// AcceptedTerms must be true: nobody gets a card without agreeing.
	AcceptedTerms bool `json:"accepted_terms" binding:"required"`
}

// publicProgramView is a program as customers see it, without the IDs and
// versions its editors work with.
type publicProgramView struct {
	Slug           string       `json:"slug"`
	Status         string       `json:"status"`
	BrandName      string       `json:"brand_name"`
	Name           string       `json:"name"`
	Reward         string       `json:"reward"`
	StampsRequired int          `json:"stamps_required"`
	DailyLimit     *int         `json:"daily_limit"`
	Locale         string       `json:"locale"`
	Style          models.Style `json:"style"`
	Texts          models.Texts `json:"texts"`
	HasLogo        bool         `json:"has_logo"`
	Wallets        walletsView  `json:"wallets"`
	DesignVersion  int          `json:"design_version"`
}

func (h *Handler) newPublicProgramView(p *services.PublicProgram) publicProgramView {
	return publicProgramView{
		Slug:           p.Program.Slug,
		Status:         p.Program.Status,
		BrandName:      p.BrandName,
		Name:           p.Program.Name,
		Reward:         p.Program.Reward,
		StampsRequired: p.Program.StampsRequired,
		DailyLimit:     p.Program.DailyLimit,
		Locale:         p.Program.Locale,
		Style:          p.Program.Style,
		Texts:          p.Program.Texts,
		HasLogo:        p.Program.LogoKey != nil,
		Wallets:        walletsView(h.wallets.Configured()),
		DesignVersion:  p.Program.DesignVersion,
	}
}

// customerCardView is a card as its customer sees it.
type customerCardView struct {
	Code      string `json:"code"`
	FirstName string `json:"first_name"`
	Stamps    int    `json:"stamps"`
	// StampsRequired and Reward are those of the round the card is in. The
	// program may promise something else from the next round on.
	StampsRequired int               `json:"stamps_required"`
	Reward         string            `json:"reward"`
	Rewards        []rewardView      `json:"rewards"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	Program        publicProgramView `json:"program"`
}

func (h *Handler) newCustomerCardView(card *services.CustomerCard) customerCardView {
	return customerCardView{
		Code:           card.Card.Code,
		FirstName:      card.Card.FirstName,
		Stamps:         card.Card.Stamps,
		StampsRequired: card.Card.RoundStampsRequired,
		Reward:         card.Card.RoundReward,
		Rewards:        newRewardViews(card.Rewards),
		CreatedAt:      card.Card.CreatedAt.UTC(),
		UpdatedAt:      card.Card.UpdatedAt.UTC(),
		Program:        h.newPublicProgramView(&card.Program),
	}
}

// joinView is a new card with the token that opens it from now on.
type joinView struct {
	Token string           `json:"token"`
	Card  customerCardView `json:"card"`
}

// slugParam reads a program's address. A malformed one cannot name anything.
func slugParam(c *gin.Context) (string, bool) {
	slug := c.Param("slug")
	if !slugPattern.MatchString(slug) {
		fail(c, services.ErrProgramNotFound)
		return "", false
	}
	return slug, true
}

func (h *Handler) getPublicProgram(c *gin.Context) {
	slug, ok := slugParam(c)
	if !ok {
		return
	}
	program, err := h.cards.PublicProgram(c.Request.Context(), slug)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.newPublicProgramView(program))
}

func (h *Handler) joinProgram(c *gin.Context) {
	slug, ok := slugParam(c)
	if !ok {
		return
	}
	var req joinRequest
	if !bind(c, &req) {
		return
	}
	card, token, err := h.cards.Join(c.Request.Context(), slug, req.FirstName, clientIP(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, joinView{Token: token, Card: h.newCustomerCardView(card)})
}

func (h *Handler) getCustomerCard(c *gin.Context) {
	card, err := h.cards.CustomerCard(c.Request.Context(), c.Param("token"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.newCustomerCardView(card))
}

func (h *Handler) deleteCustomerCard(c *gin.Context) {
	if err := h.cards.DeleteCustomerCard(c.Request.Context(), c.Param("token")); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
