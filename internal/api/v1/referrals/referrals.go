// Package referrals exposes the Refer & Earn overview.
package referrals

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) Overview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	o, err := h.Store.ReferralOverview(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	o.InviteLink = h.PublicBaseURL + "/invite/" + o.Code
	if reward, err := h.Store.GetReferralReward(r.Context()); err == nil {
		o.RewardEach = reward
	} else {
		o.RewardEach = 5
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}
