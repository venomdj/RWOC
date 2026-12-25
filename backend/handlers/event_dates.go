package handlers

import (
	"fmt"
	"strings"
	"time"
)

// normalizeEventUpdateDates converts JSON date strings to BSON-encodable times.
// Null and empty values clear optional dates. Zone-less values are treated as UTC.
func normalizeEventUpdateDates(update map[string]interface{}) error {
	if err := normalizeDateFields(update, []string{"registrationStart", "registrationEnd", "eventStart", "eventEnd"}); err != nil {
		return err
	}
	if rounds, ok := update["rounds"]; ok && rounds != nil {
		list, ok := rounds.([]interface{})
		if !ok {
			return fmt.Errorf("rounds must be an array")
		}
		for i, item := range list {
			round, ok := item.(map[string]interface{})
			if !ok {
				return fmt.Errorf("rounds[%d] must be an object", i)
			}
			if err := normalizeDateFields(round, []string{"startDate", "endDate"}); err != nil {
				return fmt.Errorf("rounds[%d]: %w", i, err)
			}
		}
	}
	return nil
}

func normalizeDateFields(fields map[string]interface{}, names []string) error {
	for _, name := range names {
		value, exists := fields[name]
		if !exists || value == nil {
			continue
		}
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s must be a date string or null", name)
		}
		str = strings.TrimSpace(str)
		if str == "" {
			fields[name] = nil
			continue
		}
		var parsed time.Time
		var err error
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"} {
			parsed, err = time.Parse(layout, str)
			if err == nil {
				break
			}
		}
		if err != nil {
			return fmt.Errorf("%s must be a valid ISO date or timestamp", name)
		}
		fields[name] = parsed.UTC()
	}
	return nil
}
