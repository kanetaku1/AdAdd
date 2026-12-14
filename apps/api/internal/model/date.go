package model

import (
	"database/sql/driver"
	"fmt"
	"time"
	// Embeds the time zone database: the MySQL driver loads Asia/Tokyo by
	// name when it connects, and the alpine image has no tzdata.
	_ "time/tzdata"
)

const dateLayout = "2006-01-02"

// JapanTimeZone is the time zone of every date and timestamp AdAdd stores:
// the system is used in Japan (spec/architecture.md#Time Zone).
var JapanTimeZone = mustLoadLocation("Asia/Tokyo")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("model: load time zone %s: %v", name, err))
	}
	return location
}

// BusinessDateOf returns the JST calendar day of the given instant, e.g. the
// default contract date for "now", whatever the time zone of the machine.
func BusinessDateOf(instant time.Time) Date {
	year, month, day := instant.In(JapanTimeZone).Date()
	return Date(time.Date(year, month, day, 0, 0, 0, 0, JapanTimeZone))
}

// ParseDate parses a "YYYY-MM-DD" string into a Date.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return Date{}, fmt.Errorf("model.ParseDate: %w (expected YYYY-MM-DD)", err)
	}
	return Date(t), nil
}

// Time converts a Date back to time.Time.
func (d Date) Time() time.Time { return time.Time(d) }

// Date is a date-only value (no time-of-day/timezone component). Used for
// fields whose wire format is a plain "YYYY-MM-DD" string per spec/api.md
// (e.g. ConfirmedSponsorship.confirmedDate), rather than RFC3339 — which is
// what encoding/json requires for a bare time.Time.
type Date time.Time

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", time.Time(d).Format(dateLayout))), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	s := string(data)
	if s == "null" {
		return nil
	}
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return fmt.Errorf("model.Date: invalid JSON value %s", s)
	}
	t, err := time.Parse(dateLayout, s[1:len(s)-1])
	if err != nil {
		return fmt.Errorf("model.Date: %w (expected YYYY-MM-DD)", err)
	}
	*d = Date(t)
	return nil
}

// Value implements driver.Valuer so GORM/database-sql can store this as a
// DATE column.
func (d Date) Value() (driver.Value, error) {
	return time.Time(d), nil
}

// Scan implements sql.Scanner so GORM/database-sql can read a DATE column
// back into this type.
func (d *Date) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	t, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("model.Date: cannot scan %T", value)
	}
	*d = Date(t)
	return nil
}
