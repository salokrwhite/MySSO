package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/service"
)

func TestWritePasswordLoginErrorPreservesCaptchaFlowAndPurpose(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name        string
		err         error
		wantFlow    string
		wantPurpose string
	}{
		{
			name: "risk captcha required",
			err: &service.CaptchaRequiredError{
				Flow:    "password_login_risk",
				Purpose: "risk_login",
			},
			wantFlow:    "password_login_risk",
			wantPurpose: "risk_login",
		},
		{
			name: "mfa captcha required",
			err: &service.CaptchaRequiredError{
				Flow:    "password_login_mfa",
				Purpose: "mfa_login",
			},
			wantFlow:    "password_login_mfa",
			wantPurpose: "mfa_login",
		},
		{
			name:        "bare ErrCaptchaRequired fallback",
			err:         service.ErrCaptchaRequired,
			wantFlow:    "password_login_mfa",
			wantPurpose: "mfa_login",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			writePasswordLoginError(c, tc.err)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rec.Code)
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if body["captcha_required"] != true {
				t.Fatalf("expected captcha_required=true, got %v", body["captcha_required"])
			}
			if body["captcha_flow"] != tc.wantFlow || body["captcha_purpose"] != tc.wantPurpose {
				t.Fatalf("expected (%s, %s), got (%v, %v)", tc.wantFlow, tc.wantPurpose, body["captcha_flow"], body["captcha_purpose"])
			}
		})
	}
}
