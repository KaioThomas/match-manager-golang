package utils

import (
	"strings"
	"time"
)

func IsEmpty(field string) bool {
	return strings.ReplaceAll(field, " ", "") == "" || field == "null"
}

func IsInvalidNumber(number int) bool {
	return !(number >= 0)
}

func DateStringToTime(date string) (time.Time, error) {
	dateFormat := "2006-01-02"

	dateParsed, error := time.Parse(dateFormat, date)

	if error != nil {
		return dateParsed, error
	}

	return dateParsed, nil
}

func DateTimeStringToTime(dateTime string) (time.Time, error) {
	dateTimeFormat := "2006-01-02 15:04:05"

	dateTimeParsed, error := time.Parse(dateTimeFormat, dateTime)

	if error != nil {
		return dateTimeParsed, error
	}

	return dateTimeParsed, nil
}