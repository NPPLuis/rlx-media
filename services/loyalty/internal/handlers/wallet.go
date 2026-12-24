package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

// walletsView says which wallets cards can be added to.
type walletsView struct {
	Google bool `json:"google"`
	Apple  bool `json:"apple"`
}

// walletView is how one wallet does with the cards of a program.
type walletView struct {
	Configured bool                `json:"configured"`
	Problems   []walletProblemView `json:"problems"`
	// ExpiresAt is when the wallet stops working unless someone renews its
	// certificate. Only Apple's has one.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// walletProblemView is why some of the last changes did not get through: of
// the program, or of so many cards.
type walletProblemView struct {
	About string `json:"about"`
	Count int64  `json:"count"`
	Error string `json:"error"`
}

func newWalletViews(s services.WalletState) gin.H {
	google := walletView{Configured: s.Configured.Google, Problems: []walletProblemView{}}
	apple := walletView{Configured: s.Configured.Apple, Problems: []walletProblemView{}}
	if !s.AppleExpires.IsZero() {
		at := s.AppleExpires.UTC()
		apple.ExpiresAt = &at
	}
	for _, p := range s.Problems {
		view, about := &google, "cards"
		switch p.Kind {
		case models.JobGoogleClass:
			about = "program"
		case models.JobApplePush:
			view = &apple
		}
		if view.Configured {
			view.Problems = append(view.Problems, walletProblemView{About: about, Count: p.Jobs, Error: p.Error})
		}
	}
	return gin.H{"google": google, "apple": apple}
}

func (h *Handler) capabilities(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"wallets": walletsView(h.wallets.Queue())})
}

func (h *Handler) getWallets(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	state, err := h.wallets.State(c.Request.Context(), caller(c), brandID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newWalletViews(state))
}

func (h *Handler) saveToGoogle(c *gin.Context) {
	url, err := h.wallets.SaveToGoogle(c.Request.Context(), c.Param("token"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"save_url": url})
}
