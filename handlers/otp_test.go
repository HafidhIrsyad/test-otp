package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"otp-service/config"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&TestOTP{})
	require.NoError(t, err)
	return db
}

type TestOTP struct {
	ID        string    `gorm:"type:varchar(36);primaryKey"`
	Email     string    `gorm:"type:varchar(255)"`
	Code      string    `gorm:"type:varchar(6)"`
	ExpiresAt time.Time `gorm:"index"`
	CreatedAt time.Time
}

func (TestOTP) TableName() string {
	return "otps"
}

type OTPHandlerTest struct {
	db  *gorm.DB
	cfg *config.OTPConfig
}

func NewTestOTPHandler(db *gorm.DB, cfg *config.OTPConfig) *OTPHandlerTest {
	return &OTPHandlerTest{db: db, cfg: cfg}
}

func (h *OTPHandlerTest) RequestOTP(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		http.Error(w, `{"error": "email is required"}`, http.StatusBadRequest)
		return
	}

	code := generateOTP(6)
	expiresAt := time.Now().Add(time.Duration(h.cfg.ExpiryMinutes) * time.Minute)

	otp := TestOTP{
		ID:        "test-id",
		Email:     email,
		Code:      code,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}

	if err := h.db.Create(&otp).Error; err != nil {
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	resp := map[string]string{"id": otp.ID, "email": email, "expires_at": expiresAt.Format(time.RFC3339)}
	json.NewEncoder(w).Encode(resp)
}

func (h *OTPHandlerTest) ValidateOTP(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	email := r.URL.Query().Get("email")
	code := r.URL.Query().Get("code")

	if email == "" || code == "" {
		http.Error(w, `{"error": "email and code are required"}`, http.StatusBadRequest)
		return
	}

	var otp TestOTP
	if err := h.db.Where("id = ? AND email = ? AND code = ?", id, email, code).First(&otp).Error; err != nil {
		http.Error(w, `{"error": "invalid OTP"}`, http.StatusNotFound)
		return
	}

	if time.Now().After(otp.ExpiresAt) {
		http.Error(w, `{"error": "OTP has expired"}`, http.StatusGone)
		return
	}

	h.db.Delete(&otp)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"valid": true, "message": "OTP validated successfully"}`))
}

func TestRequestOTP(t *testing.T) {
	db := setupTestDB(t)
	cfg := &config.OTPConfig{ExpiryMinutes: 5}
	handler := NewTestOTPHandler(db, cfg)

	w := httptest.NewRecorder()
	r, _ := http.NewRequest("GET", "/otp/request?email=test@example.com", nil)

	handler.RequestOTP(w, r)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "test@example.com", resp["email"])
	assert.NotEmpty(t, resp["id"])
	assert.NotEmpty(t, resp["expires_at"])
}

func TestRequestOTP_MissingEmail(t *testing.T) {
	db := setupTestDB(t)
	cfg := &config.OTPConfig{ExpiryMinutes: 5}
	handler := NewTestOTPHandler(db, cfg)

	w := httptest.NewRecorder()
	r, _ := http.NewRequest("GET", "/otp/request", nil)

	handler.RequestOTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "email is required")
}

func TestValidateOTP_Success(t *testing.T) {
	db := setupTestDB(t)
	cfg := &config.OTPConfig{ExpiryMinutes: 5}
	handler := NewTestOTPHandler(db, cfg)

	otp := TestOTP{
		ID:        "test-123",
		Email:     "test@example.com",
		Code:      "123456",
		ExpiresAt: time.Now().Add(5 * time.Minute),
		CreatedAt: time.Now(),
	}
	db.Create(&otp)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "test-123")
	r, _ := http.NewRequest("GET", "/otp/validate/test-123?email=test@example.com&code=123456", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ValidateOTP(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "valid")
}

func TestValidateOTP_InvalidCode(t *testing.T) {
	db := setupTestDB(t)
	cfg := &config.OTPConfig{ExpiryMinutes: 5}
	handler := NewTestOTPHandler(db, cfg)

	otp := TestOTP{
		ID:        "test-123",
		Email:     "test@example.com",
		Code:      "123456",
		ExpiresAt: time.Now().Add(5 * time.Minute),
		CreatedAt: time.Now(),
	}
	db.Create(&otp)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "test-123")
	r, _ := http.NewRequest("GET", "/otp/validate/test-123?email=test@example.com&code=wrong", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ValidateOTP(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "invalid OTP")
}

func TestValidateOTP_Expired(t *testing.T) {
	db := setupTestDB(t)
	cfg := &config.OTPConfig{ExpiryMinutes: 5}
	handler := NewTestOTPHandler(db, cfg)

	otp := TestOTP{
		ID:        "test-123",
		Email:     "test@example.com",
		Code:      "123456",
		ExpiresAt: time.Now().Add(-1 * time.Minute),
		CreatedAt: time.Now(),
	}
	db.Create(&otp)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "test-123")
	r, _ := http.NewRequest("GET", "/otp/validate/test-123?email=test@example.com&code=123456", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ValidateOTP(w, r)

	assert.Equal(t, http.StatusGone, w.Code)
	assert.Contains(t, w.Body.String(), "expired")
}

func TestGenerateOTP(t *testing.T) {
	tests := []struct {
		name   string
		length int
	}{
		{"length 4", 4},
		{"length 6", 6},
		{"length 8", 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			otp := generateOTP(tt.length)
			assert.Len(t, otp, tt.length)

			for _, c := range otp {
				assert.GreaterOrEqual(t, c, '0')
				assert.LessOrEqual(t, c, '9')
			}
		})
	}
}

func TestValidateOTP_MissingParams(t *testing.T) {
	db := setupTestDB(t)
	cfg := &config.OTPConfig{ExpiryMinutes: 5}
	handler := NewTestOTPHandler(db, cfg)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "test-123")
	r, _ := http.NewRequest("GET", "/otp/validate/test-123", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ValidateOTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
