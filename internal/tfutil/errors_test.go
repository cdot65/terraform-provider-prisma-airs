package tfutil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func httpErr(status int) error {
	return aisec.NewHTTPError("boom", aisec.ClientSideError, status)
}

func undecodableErr() error {
	err := aisec.WrapError("failed to parse response JSON", aisec.AISecSDKInternalError, errors.New("bad json"))
	err.StatusCode = http.StatusOK
	return err
}

func TestErrorClassification(t *testing.T) {
	wrapped404 := fmt.Errorf("outer: %w", httpErr(http.StatusNotFound))

	if !IsNotFound(httpErr(http.StatusNotFound)) || !IsNotFound(wrapped404) {
		t.Error("404 (including wrapped) must be not-found")
	}
	if IsNotFound(httpErr(http.StatusForbidden)) || IsNotFound(errors.New("resource not found")) {
		t.Error("only typed 404 is not-found; text matching must not count")
	}
	if !IsConflict(httpErr(http.StatusConflict)) || IsConflict(httpErr(http.StatusNotFound)) {
		t.Error("IsConflict must match only 409")
	}
	if !IsUndecodableSuccess(undecodableErr()) {
		t.Error("undecodable success must be detected")
	}
	if IsUndecodableSuccess(httpErr(http.StatusInternalServerError)) || IsUndecodableSuccess(errors.New("failed to parse response JSON")) {
		t.Error("HTTP errors and untyped text must not be undecodable success")
	}
}

func TestFinishDelete(t *testing.T) {
	ctx := context.Background()
	absent := func(context.Context) (bool, error) { return true, nil }
	present := func(context.Context) (bool, error) { return false, nil }
	failing := func(context.Context) (bool, error) { return false, errors.New("list down") }

	cases := []struct {
		name    string
		err     error
		gone    func(context.Context) (bool, error)
		wantErr bool
	}{
		{"success", nil, nil, false},
		{"success verified", nil, absent, false},
		{"success still present", nil, present, true},
		{"success refresh fails", nil, failing, true},
		{"already gone 404", httpErr(404), nil, false},
		{"undecodable but gone", undecodableErr(), absent, false},
		{"undecodable still present", undecodableErr(), present, true},
		{"undecodable refresh fails", undecodableErr(), failing, true},
		{"undecodable without refresh", undecodableErr(), nil, true},
		{"server error", httpErr(500), absent, true},
		{"forbidden", httpErr(403), absent, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			FinishDelete(ctx, tc.err, "thing", tc.gone, &diags)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("HasError=%v want %v: %v", diags.HasError(), tc.wantErr, diags)
			}
		})
	}
}

func TestRemoteOutcomeHelpers(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		wantReject  bool
		wantUnknown bool
	}{
		{"nil", nil, false, false},
		{"not sent validation", aisec.NewAISecSDKError("bad input", aisec.UserRequestPayloadError), true, false},
		{"not sent oauth", aisec.NewAISecSDKError("auth failed", aisec.OAuthError), true, false},
		{"rejected 400", httpErr(http.StatusBadRequest), true, false},
		{"rejected 403", httpErr(http.StatusForbidden), true, false},
		{"rejected 409", httpErr(http.StatusConflict), true, false},
		{"wrapped rejected", fmt.Errorf("outer: %w", httpErr(http.StatusBadRequest)), true, false},
		{"ambiguous 408", httpErr(http.StatusRequestTimeout), false, true},
		{"ambiguous 425", httpErr(http.StatusTooEarly), false, true},
		{"ambiguous 429", httpErr(http.StatusTooManyRequests), false, true},
		{"ambiguous 503", aisec.NewHTTPError("down", aisec.ServerSideError, http.StatusServiceUnavailable), false, true},
		{"ambiguous undecodable 200", undecodableErr(), false, true},
		{"untyped error", errors.New("connection reset"), false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsRejected(tc.err); got != tc.wantReject {
				t.Errorf("IsRejected=%v want %v", got, tc.wantReject)
			}
			if got := OutcomeUnknown(tc.err); got != tc.wantUnknown {
				t.Errorf("OutcomeUnknown=%v want %v", got, tc.wantUnknown)
			}
		})
	}
}
