package shelterluv

import (
	"bytes"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Shelterluv is loose about types. An id is a string in one feed and a
// number in the next, a timestamp is a number or a string of digits, a flag
// is true, 1 or "Yes", an object that isn't there is {} or null, and a list
// is now and then a list of lists. The functions here read each kind of
// value from whatever was sent, and answer the zero value for what can't be
// read: one odd field must not cost a caller the whole page.

// parse reads JSON, keeping each number as its digits so that an id is not
// rounded on its way through a float.
func parse(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	err := decoder.Decode(&value)
	return value, err
}

// loose is parse for a value that may be missing or malformed, which reads
// as nil.
func loose(data []byte) any {
	value, _ := parse(data)
	return value
}

func asText(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		return strconv.FormatBool(value)
	}
	return ""
}

func asFlag(value any) bool {
	switch value := value.(type) {
	case bool:
		return value
	case json.Number:
		number, err := value.Float64()
		return err == nil && number == 1
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "y":
			return true
		}
	}
	return false
}

func asNumber(value any) (float64, bool) {
	var number float64
	var err error
	switch value := value.(type) {
	case json.Number:
		number, err = value.Float64()
	case string:
		number, err = strconv.ParseFloat(strings.TrimSpace(value), 64)
	default:
		return 0, false
	}
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	return number, true
}

var unixTimestamp = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// asTime reads a Unix timestamp, written as a number or as a string of
// digits. A time in RFC 3339 is read too, which is how a record marshalled
// by this library writes one.
func asTime(value any) time.Time {
	switch value := value.(type) {
	case json.Number:
		if seconds, ok := asNumber(value); ok {
			return unixTime(seconds)
		}
	case string:
		value = strings.TrimSpace(value)
		if unixTimestamp.MatchString(value) {
			if seconds, ok := asNumber(value); ok {
				return unixTime(seconds)
			}
		}
		if moment, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return moment.UTC()
		}
	}
	return time.Time{}
}

func unixTime(seconds float64) time.Time {
	whole, fraction := math.Modf(seconds)
	return time.Unix(int64(whole), int64(math.Round(fraction*1e9))).UTC()
}

// asTexts reads a list of strings or numbers, however deeply it is nested.
func asTexts(value any) []string {
	switch value := value.(type) {
	case string, json.Number:
		return []string{asText(value)}
	case []any:
		var texts []string
		for _, item := range value {
			texts = append(texts, asTexts(item)...)
		}
		return texts
	}
	return nil
}

// asObjects reads a list of objects, however deeply it is nested, or one
// object alone. An empty object stands for nothing and is left out.
func asObjects(value any) []map[string]any {
	switch value := value.(type) {
	case map[string]any:
		if len(value) > 0 {
			return []map[string]any{value}
		}
	case []any:
		var objects []map[string]any
		for _, item := range value {
			objects = append(objects, asObjects(item)...)
		}
		return objects
	}
	return nil
}
