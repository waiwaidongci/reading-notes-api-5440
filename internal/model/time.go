package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const timeFormat = time.RFC3339

// Time stores values as UTC RFC3339 strings in SQLite and JSON.
type Time struct {
	time.Time
}

func NewTime(t time.Time) Time {
	return Time{Time: t.UTC()}
}

func Now() Time {
	return NewTime(time.Now())
}

func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.UTC().Format(timeFormat))
}

func (t *Time) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		t.Time = time.Time{}
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	parsed, err := time.Parse(timeFormat, value)
	if err != nil {
		return err
	}
	t.Time = parsed.UTC()
	return nil
}

func (t *Time) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		t.Time = time.Time{}
		return nil
	case time.Time:
		t.Time = v.UTC()
		return nil
	case string:
		parsed, err := time.Parse(timeFormat, v)
		if err != nil {
			return err
		}
		t.Time = parsed.UTC()
		return nil
	case []byte:
		parsed, err := time.Parse(timeFormat, string(v))
		if err != nil {
			return err
		}
		t.Time = parsed.UTC()
		return nil
	default:
		return fmt.Errorf("model.Time: unsupported scan type %T", value)
	}
}

func (t Time) Value() (driver.Value, error) {
	if t.IsZero() {
		return nil, nil
	}
	return t.Time.UTC().Format(timeFormat), nil
}
