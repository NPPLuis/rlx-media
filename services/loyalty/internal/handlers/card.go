package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

type stampRequest struct {
	Count int `json:"count" binding:"required,min=1,max=10"`
}

type claimRequest struct {
	// RewardID picks one of the card's rewards. Without it the oldest is
	// given.
	RewardID *uuid.UUID `json:"reward_id"`
}

type rewardView struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

func newRewardViews(rewards []models.CardReward) []rewardView {
	views := make([]rewardView, len(rewards))
	for i, r := range rewards {
		views[i] = rewardView{ID: r.ID, Title: r.Title}
	}
	return views
}

// cardRow is a card as it appears in a listing.
type cardRow struct {
	Code      string `json:"code"`
	FirstName string `json:"first_name"`
	Stamps    int    `json:"stamps"`
	// StampsRequired and Reward are those of the round the card is in.
	StampsRequired int       `json:"stamps_required"`
	Reward         string    `json:"reward"`
	Visits         int       `json:"visits"`
	UnusedRewards  int       `json:"unused_rewards"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func newCardRow(card *models.Card, unusedRewards int) cardRow {
	return cardRow{
		Code:           card.Code,
		FirstName:      card.FirstName,
		Stamps:         card.Stamps,
		StampsRequired: card.RoundStampsRequired,
		Reward:         card.RoundReward,
		Visits:         card.Visits,
		UnusedRewards:  unusedRewards,
		CreatedAt:      card.CreatedAt.UTC(),
		UpdatedAt:      card.UpdatedAt.UTC(),
	}
}

// cardView is a card as a member who stamps it sees it.
type cardView struct {
	cardRow
	Rewards []rewardView `json:"rewards"`
	// RemainingToday is null when the program has no daily limit.
	RemainingToday *int `json:"remaining_today"`
}

func newCardView(s *services.CardState) cardView {
	return cardView{
		cardRow:        newCardRow(&s.Card, len(s.Rewards)),
		Rewards:        newRewardViews(s.Rewards),
		RemainingToday: s.RemainingToday,
	}
}

// eventView is one action on a card. Rewards are the ones a stamp earned or
// a claim gave.
type eventView struct {
	ID      uuid.UUID `json:"id"`
	Type    string    `json:"type"`
	Count   int       `json:"count"`
	ActorID uuid.UUID `json:"actor_id"`
	// ActorName is the name of the team's phone that did it, null for a member:
	// this service does not know their names.
	ActorName *string      `json:"actor_name"`
	Rewards   []rewardView `json:"rewards"`
	CreatedAt time.Time    `json:"created_at"`
	UndoneAt  *time.Time   `json:"undone_at"`
}

func newEventView(s services.EventState) eventView {
	view := eventView{
		ID:        s.Event.ID,
		Type:      s.Event.Type,
		Count:     s.Event.Count,
		ActorID:   s.Event.ActorID,
		Rewards:   newRewardViews(s.Rewards),
		CreatedAt: s.Event.CreatedAt.UTC(),
	}
	if s.Event.UndoneAt != nil {
		at := s.Event.UndoneAt.UTC()
		view.UndoneAt = &at
	}
	return view
}

type cardDetailsView struct {
	cardView
	Events []eventView `json:"events"`
}

type actionView struct {
	Event eventView `json:"event"`
	Card  cardView  `json:"card"`
}

func newActionView(r *services.ActionResult) actionView {
	return actionView{Event: newEventView(r.Event), Card: newCardView(&r.Card)}
}

func (h *Handler) listCards(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	query, ok := searchQuery(c)
	if !ok {
		return
	}
	sort := c.DefaultQuery("sort", "-updated_at")
	if !repositories.ValidCardSort(sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of first_name, visits, created_at, updated_at, optionally prefixed with - for descending")
		return
	}
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	cards, total, err := h.cards.List(c.Request.Context(), caller(c), brandID, query, sort, page)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]cardRow, len(cards))
	for i := range cards {
		data[i] = newCardRow(&cards[i].Card, cards[i].UnusedRewards)
	}
	listResponse(c, data, page, total)
}

func (h *Handler) getCard(c *gin.Context) {
	brandID, ok := brandOf(c)
	if !ok {
		return
	}
	details, err := h.cards.Get(c.Request.Context(), caller(c), brandID, c.Param("code"))
	if err != nil {
		fail(c, err)
		return
	}
	if caller(c).Brand != uuid.Nil {
		c.JSON(http.StatusOK, newCardView(&details.CardState))
		return
	}
	events := make([]eventView, len(details.Events))
	for i, event := range details.Events {
		events[i] = newEventView(event)
		if name, ok := details.Phones[event.Event.ActorID]; ok {
			events[i].ActorName = &name
		}
	}
	c.JSON(http.StatusOK, cardDetailsView{cardView: newCardView(&details.CardState), Events: events})
}

func (h *Handler) deleteCard(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	if err := h.cards.Delete(c.Request.Context(), caller(c), brandID, c.Param("code")); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) stampCard(c *gin.Context) {
	brandID, ok := brandOf(c)
	if !ok {
		return
	}
	key, ok := idempotencyKey(c)
	if !ok {
		return
	}
	var req stampRequest
	if !bind(c, &req) {
		return
	}
	result, err := h.cards.Stamp(c.Request.Context(), caller(c), brandID, c.Param("code"), key, req.Count)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newActionView(result))
}

func (h *Handler) claimReward(c *gin.Context) {
	brandID, ok := brandOf(c)
	if !ok {
		return
	}
	key, ok := idempotencyKey(c)
	if !ok {
		return
	}
	// The body is only needed to pick a reward.
	var req claimRequest
	if c.Request.ContentLength != 0 && !bind(c, &req) {
		return
	}
	result, err := h.cards.Claim(c.Request.Context(), caller(c), brandID, c.Param("code"), key, req.RewardID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newActionView(result))
}

func (h *Handler) undoEvent(c *gin.Context) {
	brandID, ok := brandOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id", services.ErrEventNotFound)
	if !ok {
		return
	}
	result, err := h.cards.Undo(c.Request.Context(), caller(c), brandID, id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newActionView(result))
}
