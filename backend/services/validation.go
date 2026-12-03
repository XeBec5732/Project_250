// Package services contains business rules and validation, sitting between
// HTTP handlers and repositories.
package services

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// ValidateResource converts a decoded JSON object into column values that are
// safe to store, using the resource's field whitelist. Unknown keys are ignored.
// Missing fields receive their default (PUT = full replacement).
func ValidateResource(res *models.Resource, in map[string]any) (map[string]any, error) {
	out := map[string]any{}
	errs := map[string]string{}

	for _, f := range res.Fields {
		raw, present := in[f.Name]
		if !present || raw == nil {
			raw = f.Default
		}
		v, msg := convertField(f, raw)
		if msg != "" {
			errs[f.Name] = msg
			continue
		}
		out[f.Name] = v
	}

	// cross-field rule for gallery: an image belongs to at most one parent
	if res.Name == "gallery" && out["activity_id"] != nil && out["sports_event_id"] != nil {
		errs["sports_event_id"] = "Choose either an activity or a sports event, not both."
	}
	if len(errs) > 0 {
		return nil, utils.ValidationError(errs)
	}
	return out, nil
}

func convertField(f models.Field, raw any) (any, string) {
	switch f.Type {
	case models.FText, models.FLongText, models.FURL:
		s := ""
		switch t := raw.(type) {
		case nil:
		case string:
			s = t
		case json.Number:
			s = t.String()
		default:
			return nil, "Must be text."
		}
		s = utils.Clean(s)
		if f.Type == models.FText {
			s = strings.Join(strings.Fields(s), " ") // single line
		}
		if f.Required && s == "" {
			return nil, f.Label + " is required."
		}
		if f.Max > 0 && utils.TooLong(s, f.Max) {
			return nil, fmt.Sprintf("Must be at most %d characters.", f.Max)
		}
		if f.Type == models.FURL && !utils.IsSafeURL(s) {
			return nil, "Must be a site path (/uploads/...) or an http(s) URL."
		}
		return s, ""

	case models.FInt:
		var n int64
		switch t := raw.(type) {
		case nil:
			if f.Required {
				return nil, f.Label + " is required."
			}
			return nil, ""
		case json.Number:
			x, err := t.Int64()
			if err != nil {
				return nil, "Must be a whole number."
			}
			n = x
		case float64:
			n = int64(t)
		case int:
			n = int64(t)
		case string:
			t = strings.TrimSpace(t)
			if t == "" {
				if f.Required {
					return nil, f.Label + " is required."
				}
				return nil, ""
			}
			x, err := strconv.ParseInt(t, 10, 64)
			if err != nil {
				return nil, "Must be a whole number."
			}
			n = x
		default:
			return nil, "Must be a whole number."
		}
		if n < int64(f.Min) || (f.Max > 0 && n > int64(f.Max)) {
			return nil, fmt.Sprintf("Must be between %d and %d.", f.Min, f.Max)
		}
		return n, ""

	case models.FBool:
		switch t := raw.(type) {
		case nil:
			return false, ""
		case bool:
			return t, ""
		case string:
			b, err := strconv.ParseBool(t)
			if err != nil {
				return nil, "Must be true or false."
			}
			return b, ""
		}
		return nil, "Must be true or false."

	case models.FDate:
		s, _ := raw.(string)
		s = strings.TrimSpace(s)
		if s == "" {
			if f.Required {
				return nil, f.Label + " is required."
			}
			return nil, ""
		}
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return nil, "Use the format YYYY-MM-DD."
		}
		return s, ""

	case models.FEnum:
		s, _ := raw.(string)
		s = strings.TrimSpace(s)
		if !slices.Contains(f.Options, s) {
			return nil, "Please choose a valid option."
		}
		return s, ""
	}
	return nil, "Unsupported field."
}

// ParseFilterValue converts a ?field=value query parameter to the field's type.
func ParseFilterValue(f models.Field, s string) (any, bool) {
	switch f.Type {
	case models.FBool:
		b, err := strconv.ParseBool(s)
		return b, err == nil
	case models.FInt:
		n, err := strconv.ParseInt(s, 10, 64)
		return n, err == nil
	case models.FEnum:
		return s, slices.Contains(f.Options, s)
	default:
		return s, len(s) <= 200
	}
}
