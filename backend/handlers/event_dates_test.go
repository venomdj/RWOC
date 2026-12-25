package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
)

func TestNormalizeEventUpdateDatesStoresBSONDates(t *testing.T) {
	var update map[string]interface{}
	if err := json.Unmarshal([]byte(`{"eventStart":"2026-12-25T10:30:00+05:30","eventEnd":"","registrationStart":null,"rounds":[{"startDate":"2026-12-26T09:15","endDate":"2026-12-26"}]}`), &update); err != nil {
		t.Fatal(err)
	}
	if err := normalizeEventUpdateDates(update); err != nil {
		t.Fatal(err)
	}
	if got := update["eventStart"].(time.Time); !got.Equal(time.Date(2026, 12, 25, 5, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected time: %v", got)
	}
	data, err := bson.Marshal(update)
	if err != nil {
		t.Fatal(err)
	}
	raw := bson.Raw(data)
	if raw.Lookup("eventStart").Type != bsontype.DateTime || raw.Lookup("eventEnd").Type != bsontype.Null || raw.Lookup("registrationStart").Type != bsontype.Null {
		t.Fatal("event dates were not stored as BSON dates or null")
	}
	round := raw.Lookup("rounds").Array().Index(0).Value().Document()
	if round.Lookup("startDate").Type != bsontype.DateTime || round.Lookup("endDate").Type != bsontype.DateTime {
		t.Fatal("round dates were not stored as BSON dates")
	}
}

func TestNormalizeEventUpdateDatesRejectsInvalidValues(t *testing.T) {
	for _, body := range []string{
		`{"eventStart":"not-a-date"}`,
		`{"registrationEnd":123}`,
		`{"rounds":[{"endDate":"2026-02-30"}]}`,
	} {
		var update map[string]interface{}
		if err := json.Unmarshal([]byte(body), &update); err != nil {
			t.Fatal(err)
		}
		if err := normalizeEventUpdateDates(update); err == nil {
			t.Errorf("expected an error for %s", body)
		}
	}
}
