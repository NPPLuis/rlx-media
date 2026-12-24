package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

type inviteRequest struct {
	// Name is who has the phone, such as "Ana" or "Counter".
	Name string `json:"name" binding:"required,notblank,oneline,max=40"`
}

type joinTeamRequest struct {
	Code string `json:"code" binding:"required,max=100"`
}

// teamDeviceView is a phone of the team, or a link nobody has opened yet.
type teamDeviceView struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	// JoinedAt is null until the link is opened, which has to be before
	// InviteExpiresAt.
	JoinedAt        *time.Time `json:"joined_at"`
	InviteExpiresAt *time.Time `json:"invite_expires_at"`
	LastUsedAt      *time.Time `json:"last_used_at"`
}

func newTeamDeviceView(d *models.TeamDevice) teamDeviceView {
	utc := func(at *time.Time) *time.Time {
		if at == nil {
			return nil
		}
		in := at.UTC()
		return &in
	}
	return teamDeviceView{
		ID: d.ID, Name: d.Name, CreatedAt: d.CreatedAt.UTC(),
		JoinedAt: utc(d.JoinedAt), InviteExpiresAt: utc(d.InviteExpiresAt), LastUsedAt: utc(d.LastUsedAt),
	}
}

func (h *Handler) listTeamDevices(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	devices, total, err := h.team.List(c.Request.Context(), caller(c), brandID, page)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]teamDeviceView, len(devices))
	for i := range devices {
		data[i] = newTeamDeviceView(&devices[i])
	}
	listResponse(c, data, page, total)
}

func (h *Handler) inviteTeamDevice(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	var req inviteRequest
	if !bind(c, &req) {
		return
	}
	device, link, err := h.team.Invite(c.Request.Context(), caller(c), brandID, req.Name)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"device": newTeamDeviceView(device), "invite_url": link})
}

func (h *Handler) removeTeamDevice(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id", services.ErrDeviceNotFound)
	if !ok {
		return
	}
	if err := h.team.Remove(c.Request.Context(), caller(c), brandID, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) joinTeam(c *gin.Context) {
	var req joinTeamRequest
	if !bind(c, &req) {
		return
	}
	token, err := h.team.Join(c.Request.Context(), req.Code)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// phoneView is what a phone of the team knows about itself.
type phoneView struct {
	Name          string `json:"name"`
	BrandName     string `json:"brand_name"`
	ProgramName   string `json:"program_name"`
	ProgramStatus string `json:"program_status"`
}

func (h *Handler) getPhone(c *gin.Context) {
	phone, err := h.team.Phone(c.Request.Context(), device(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, phoneView{
		Name: phone.Device.Name, BrandName: phone.Brand, ProgramName: phone.Program.Name, ProgramStatus: phone.Program.Status,
	})
}

func (h *Handler) leaveTeam(c *gin.Context) {
	if err := h.team.Leave(c.Request.Context(), device(c)); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// device returns the phone that sends the request. Every route that calls it
// sits behind authenticateDevice.
func device(c *gin.Context) *models.TeamDevice { return c.MustGet(deviceKey).(*models.TeamDevice) }
