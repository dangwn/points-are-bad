package schema

import (
	"database/sql/driver"
	"fmt"
	"time"
)

const dateFormat = "2006-01-02"

// Date is a time.Time wrapper that serializes as YYYY-MM-DD.
type Date time.Time

// DateRange contains filters for fetching matches by day or date range.
type DateRange struct {
	StartDate *Date `json:"start_date" query:"start_date" form:"start_date"`
	EndDate   *Date `json:"end_date" query:"end_date" form:"end_date"`
	MatchDay  *int  `json:"match_day" query:"match_day" form:"match_day"`
}

func (d *Date) parse(value string) error {
	t, err := time.Parse(dateFormat, value)
	if err != nil {
		return err
	}
	*d = Date(t)
	return nil
}

// UnmarshalJSON parses a JSON date string in YYYY-MM-DD format.
func (d *Date) UnmarshalJSON(bs []byte) error {
	if len(bs) == 2 {
		*d = Date{}
		return nil
	}
	t, err := time.Parse(`"`+dateFormat+`"`, string(bs))
	if err != nil {
		return err
	}
	*d = Date(t)
	return nil
}

// UnmarshalText parses a plain date string in YYYY-MM-DD format.
func (d *Date) UnmarshalText(text []byte) error {
	return d.parse(string(text))
}

// UnmarshalParam parses query/path date values for Gin binding.
func (d *Date) UnmarshalParam(param string) error {
	return d.parse(param)
}

// MarshalJSON encodes Date as a JSON YYYY-MM-DD string.
func (d *Date) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, len(dateFormat)+2)
	b = append(b, '"')
	b = time.Time(*d).AppendFormat(b, dateFormat)
	b = append(b, '"')
	return b, nil
}

// Value implements driver.Valuer for database storage.
func (d Date) Value() (driver.Value, error) {
	if d.String() == "0001-01-01" {
		return nil, nil
	}
	return []byte(time.Time(d).Format(dateFormat)), nil
}

// Scan implements sql.Scanner for database retrieval.
func (d *Date) Scan(v interface{}) error {
	switch value := v.(type) {
	case nil:
		*d = Date{}
		return nil
	case time.Time:
		*d = Date(value.UTC())
		return nil
	case []byte:
		return d.parse(string(value))
	case string:
		return d.parse(value)
	default:
		return fmt.Errorf("unsupported date scan type %T", v)
	}
}

// String returns Date formatted as YYYY-MM-DD.
func (d Date) String() string {
	return time.Time(d).Format(dateFormat)
}
