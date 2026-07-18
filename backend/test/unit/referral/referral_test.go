package referral

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

// referralCode registers a user and returns (userID, accessToken, referral_code).
func referralCode(t *testing.T, e *helpers.TestEnv, email string) (string, string, string) {
	t.Helper()
	userID, access := helpers.RegisterUser(t, e, email, "password123")
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/referrals"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var o struct {
		Code       string `json:"code"`
		InviteLink string `json:"invite_link"`
	}
	helpers.Decode(t, body, &o)
	if o.Code == "" || o.InviteLink == "" {
		t.Fatalf("missing code/link: %s", body)
	}
	return userID, access, o.Code
}

func TestReferralBothCreditedOnFirstTopUp(t *testing.T) {
	e := helpers.NewTestEnv(t)
	referrerID, referrerAccess, code := referralCode(t, e, "alice@test.local")

	// Friend registers WITH the code.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil,
		map[string]any{"email": "bob@test.local", "password": "password123", "referral_code": code})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var reg struct {
		User struct{ ID string } `json:"user"`
	}
	helpers.Decode(t, body, &reg)
	friendID := reg.User.ID

	// Both balances start at 0.
	rw, _ := e.Store.GetWalletByUser(t.Context(), referrerID)
	fw, _ := e.Store.GetWalletByUser(t.Context(), friendID)
	if rw.Balance != 0 || fw.Balance != 0 {
		t.Fatalf("starting balances not zero: %v %v", rw.Balance, fw.Balance)
	}

	// Referrer sees 1 pending referral.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/referrals"), helpers.Bearer(referrerAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var ov struct {
		FriendsSignedUp int64   `json:"friends_signed_up"`
		Pending         int64   `json:"pending"`
		CreditsEarned   float64 `json:"credits_earned"`
		RewardEach      float64 `json:"reward_each"`
	}
	helpers.Decode(t, body, &ov)
	if ov.FriendsSignedUp != 1 || ov.Pending != 1 || ov.CreditsEarned != 0 {
		t.Fatalf("pending overview wrong: %+v", ov)
	}

	// Friend makes their first top-up → reward both (reward_each = 5 in memstore).
	rewarded, err := e.Store.RewardReferralOnFirstTopUp(t.Context(), friendID, ov.RewardEach)
	if err != nil || !rewarded {
		t.Fatalf("reward: rewarded=%v err=%v", rewarded, err)
	}
	rw, _ = e.Store.GetWalletByUser(t.Context(), referrerID)
	fw, _ = e.Store.GetWalletByUser(t.Context(), friendID)
	if rw.Balance != ov.RewardEach || fw.Balance != ov.RewardEach {
		t.Fatalf("both should be credited %v: referrer=%v friend=%v", ov.RewardEach, rw.Balance, fw.Balance)
	}

	// Idempotent: a second reward call does nothing.
	rewarded, _ = e.Store.RewardReferralOnFirstTopUp(t.Context(), friendID, ov.RewardEach)
	if rewarded {
		t.Fatal("referral rewarded twice")
	}
	rw, _ = e.Store.GetWalletByUser(t.Context(), referrerID)
	if rw.Balance != ov.RewardEach {
		t.Fatalf("referrer double-credited: %v", rw.Balance)
	}

	// Overview now shows rewarded.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/referrals"), helpers.Bearer(referrerAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	helpers.Decode(t, body, &ov)
	if ov.Pending != 0 || ov.CreditsEarned != rw.Balance {
		t.Fatalf("rewarded overview wrong: %+v (earned should be %v)", ov, rw.Balance)
	}
}

func TestReferralInvalidCodeStillRegisters(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil,
		map[string]any{"email": "nocode@test.local", "password": "password123", "referral_code": "FRE-doesnotexist"})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
}

func TestReferralNoSelfReferral(t *testing.T) {
	e := helpers.NewTestEnv(t)
	// A user can't refer themselves even if they somehow pass their own code — no reward path exists.
	friendID, _, code := referralCode(t, e, "solo@test.local")
	if err := e.Store.RecordReferral(t.Context(), code, friendID); err != nil {
		t.Fatalf("record self: %v", err)
	}
	rewarded, _ := e.Store.RewardReferralOnFirstTopUp(t.Context(), friendID, 5)
	if rewarded {
		t.Fatal("self-referral should never reward")
	}
}

func TestReferralRequiresAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/referrals"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}
