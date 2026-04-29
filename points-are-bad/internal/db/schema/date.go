package schema

import (
	"time"

	driver "database/sql/driver"
)

const dateFormat = "2006-01-02"

type Date time.Time

type DateRange struct {
	StartDate *Date `json:"start_date" query:"start_date" form:"start_date"`
	EndDate   *Date `json:"end_date" query:"end_date" form:"end_date"`
}

func (d *Date) UnmarshalJSON(bs []byte) error {
	if len(bs) == 2 {
		*d = Date{}
		return nil
	}

	if newDate, err := time.Parse(`"`+dateFormat+`"`, string(bs)); err != nil {
		return err
	} else {
		*d = Date(newDate)
		return nil
	}
}

func (d *Date) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, len(dateFormat)+2)
	b = append(b, '"')
	b = time.Time(*d).AppendFormat(b, dateFormat)
	b = append(b, '"')
	return b, nil
}

func (d Date) Value() (driver.Value, error) {
	if d.String() == "0001-01-01" {
		return nil, nil
	}
	return []byte(time.Time(d).Format(dateFormat)), nil
}

func (d *Date) Scan(v interface{}) error {
	dDate, err := time.Parse("2006-01-02 00:00:00 +0000 UTC", v.(time.Time).String())
	if err != nil {
		return err
	}
	*d = Date(dDate)
	return nil
}

func (d Date) String() string {
	return time.Time(d).Format(dateFormat)
}
