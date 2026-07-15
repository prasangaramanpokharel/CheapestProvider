package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/models"
)

func TestUserNeverSerializesPassword(t *testing.T) {
	u := models.User{ID: "u1", Email: "x@y.z", Status: "active", PasswordHash: "super-secret-hash"}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(b), "super-secret-hash") || strings.Contains(string(b), "password") {
		t.Fatalf("password leaked in JSON: %s", b)
	}
}

func TestUserOmitsNilName(t *testing.T) {
	b, _ := json.Marshal(models.User{ID: "u1", Email: "x@y.z"})
	if strings.Contains(string(b), "\"name\"") {
		t.Fatalf("nil name should be omitted: %s", b)
	}
	name := "Ada"
	b, _ = json.Marshal(models.User{ID: "u1", Email: "x@y.z", Name: &name})
	if !strings.Contains(string(b), "Ada") {
		t.Fatalf("name should be present: %s", b)
	}
}

func TestAPIKeyPlainOmittedWhenEmpty(t *testing.T) {
	b, _ := json.Marshal(models.APIKey{ID: "k1", KeyPrefix: "sk-gw-ab", Type: "personal", CreatedAt: time.Now()})
	if strings.Contains(string(b), "\"plain\"") {
		t.Fatalf("empty plain should be omitted: %s", b)
	}
	b, _ = json.Marshal(models.APIKey{ID: "k1", Plain: "sk-gw-secret"})
	if !strings.Contains(string(b), "sk-gw-secret") {
		t.Fatalf("plain should be present on creation: %s", b)
	}
}
