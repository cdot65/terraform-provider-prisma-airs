package tfutil

import (
	"context"
	"errors"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// IsNotFound reports whether err is an SDK 404 (server-side or a client-side
// lookup miss). Never match on error text.
func IsNotFound(err error) bool {
	return aisec.IsNotFound(err)
}

// IsConflict reports whether err is an SDK 409.
func IsConflict(err error) bool {
	return errors.Is(err, aisec.ErrConflict)
}

// IsRejected reports whether err is a typed SDK failure whose remote mutation
// definitely did not apply (not sent or explicitly rejected with a non-ambiguous 4xx).
func IsRejected(err error) bool {
	var sdkErr *aisec.AISecSDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	return sdkErr.RemoteOutcome == aisec.RemoteOutcomeRejected || sdkErr.RemoteOutcome == aisec.RemoteOutcomeNotSent
}

// OutcomeUnknown reports whether a failed mutation may still have applied remotely
// (timeout, throttling, 5xx, undecodable 2xx, or untyped transport error).
func OutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *aisec.AISecSDKError
	if errors.As(err, &sdkErr) {
		return sdkErr.RemoteOutcome == aisec.RemoteOutcomeUnknown
	}
	return true
}

// IsUndecodableSuccess reports whether err is the SDK's "HTTP success but the
// body could not be decoded" failure. The remote operation may have completed,
// so callers must refresh before deciding whether to repeat or fail.
func IsUndecodableSuccess(err error) bool {
	var sdkErr *aisec.AISecSDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	return (sdkErr.StatusCode >= 200 && sdkErr.StatusCode < 300) && sdkErr.ErrorType == aisec.AISecSDKInternalError
}

// FinishDelete interprets the result of a delete call.
//
//   - nil error: success.
//   - 404: the object is already gone, which is the desired end state.
//   - undecodable success body: the delete may have been applied; call gone to
//     refresh and treat a confirmed absence as success.
//
// Anything else is reported as an error. gone may be nil when no refresh is
// possible, in which case undecodable bodies are reported as errors.
func FinishDelete(ctx context.Context, err error, what string, gone func(context.Context) (bool, error), diags *diag.Diagnostics) {
	if err == nil || IsNotFound(err) || IsUndecodableSuccess(err) {
		if gone == nil {
			if err == nil || IsNotFound(err) {
				return
			}
		} else {
			absent, checkErr := gone(ctx)
			if checkErr != nil {
				diags.AddError("Failed to verify deletion of "+what, checkErr.Error())
				return
			}
			if absent {
				tflog.Debug(ctx, "delete or archive confirmed", map[string]any{"resource": what})
				return
			}
			diags.AddError("Deletion of "+what+" not confirmed", "The service still reports the object as present. Retry destroy after checking its lifecycle status.")
			return
		}
	}

	diags.AddError("Failed to delete "+what, err.Error())
}
