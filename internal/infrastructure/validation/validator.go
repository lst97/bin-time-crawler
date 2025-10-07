package validation

import (
	"context"
	"fmt"
	"slices"

	"bin-time-crawler/internal/infrastructure/logging"
)

// ValidateObject ensures an object has required fields, optionally allowing extra fields but warning about them.
func ValidateObject(ctx context.Context, logger *logging.Logger, entity string, object map[string]any, required []string, allowed []string) error {
	missing := missingFields(object, required)
	if len(missing) > 0 {
		if logger != nil {
			logger.ErrorMissingFields(ctx, entity, missing)
		}
		return fmt.Errorf("%s missing required fields: %v", entity, missing)
	}

	if len(allowed) == 0 {
		return nil
	}

	extras := extraFields(object, allowed)
	if len(extras) > 0 && logger != nil {
		logger.WarnExtraFields(ctx, entity, extras)
	}

	return nil
}

func missingFields(object map[string]any, required []string) []string {
	missing := make([]string, 0)
	for _, key := range required {
		if _, ok := object[key]; !ok {
			missing = append(missing, key)
		}
	}
	return missing
}

func extraFields(object map[string]any, allowed []string) []string {
	extras := make([]string, 0)
	for key := range object {
		if !slices.Contains(allowed, key) {
			extras = append(extras, key)
		}
	}
	return extras
}
