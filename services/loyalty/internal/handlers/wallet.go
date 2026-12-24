package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

// walletsView says which wallets cards can be added to.
type walletsView struct {
	Google bool `json:"google"`
}

// walletView is how one wallet does with the cards of a program.
type walletView struct {
	Configured bool                `json:"configured"`
	Problems   []walletProblemView `json:"problems"`
}

// walletProblemView is why some of the last changes did not get through: of
// the program, or of so many cards.
type walletProblemView struct {
	About string `json:"about"`
	Count int64  `json:"count"`
	Error string `json:"error"`
}

func newWalletView(s services.WalletState) walletView {
	view := walletView{Configured: s.Configured, Problems: make([]walletProblemView, len(s.Problems))}
	for i, p := range s.Problems {
		about := "cards"
		if p.Kind == models.JobGoogleClass {
			about = "program"
		}
		view.Problems[i] = walletProblemView{About: about, Count: p.Jobs, Error: p.Error}
	}
	return view
}

func (h *Handler) capabilities(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"wallets": walletsView(h.wallets.Configured())})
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
	c.JSON(http.StatusOK, gin.H{"google": newWalletView(state)})
}

func (h *Handler) saveToGoogle(c *gin.Context) {
	url, err := h.wallets.SaveToGoogle(c.Request.Context(), c.Param("token"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"save_url": url})
}
