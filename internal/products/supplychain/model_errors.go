package supplychain

import (
	"errors"
	"fmt"

	"github.com/cdot65/prisma-airs-go/aisec"
)

var (
	validModelSourceTypes = []string{
		"LOCAL",
		"HUGGING_FACE",
		"S3",
		"GCS",
		"AZURE",
		"ARTIFACTORY",
		"GITLAB",
		"ALL",
	}
	validRuleStates = []string{
		"DISABLED",
		"ALLOWING",
		"BLOCKING",
	}
	validArtifactTypes = []string{
		"MODEL",
		"SKILL",
	}
	validArtifactScanStatuses = []string{
		"CLASSIFYING",
		"ANALYZING",
		"PARTIALLY_COMPLETED",
		"COMPLETED",
		"FAILED",
	}
)

// modelSecError publishes status/error class without echoing raw upstream API
// response bodies that could carry internal identifiers or sensitive payloads.
func modelSecError(err error) string {
	var sdk *aisec.AISecSDKError
	if errors.As(err, &sdk) {
		if sdk.StatusCode != 0 {
			return fmt.Sprintf("Supply Chain Security API returned HTTP %d. Check authorization, endpoint settings, and service availability.", sdk.StatusCode)
		}
		return fmt.Sprintf("Supply Chain Security SDK request failed (%s).", sdk.ErrorType)
	}
	return err.Error()
}

type modelSecRedactedError struct{ cause error }

func (e modelSecRedactedError) Error() string { return modelSecError(e.cause) }
func (e modelSecRedactedError) Unwrap() error { return e.cause }

func modelSecSafeError(err error) error {
	if err == nil {
		return nil
	}
	return modelSecRedactedError{cause: err}
}
