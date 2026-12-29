package shelterluv

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// decodeRecord fills the struct that record points at from a JSON object,
// and keeps the object itself in raw, unless that is nil. Each field is
// filled from the member its json tag names, read loosely (see loose.go), so
// a record type is no more than its fields and their tags. A member with no
// field is left in raw alone; a field with no member is left zero.
//
// The fields may be a string, bool, int, float64 or time.Time, a []string, a
// pointer to a nested record or a slice of nested records.
func decodeRecord(data []byte, record any, raw *json.RawMessage) error {
	value, err := parse(data)
	if err != nil {
		return err
	}
	if value == nil {
		return nil
	}
	object, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("shelterluv: %T is read from a JSON object, which this is not", record)
	}

	into := reflect.ValueOf(record).Elem()
	into.SetZero()
	fill(into, object)
	if raw != nil {
		*raw = bytes.Clone(data)
	}
	return nil
}

func fill(into reflect.Value, object map[string]any) {
	for i := range into.NumField() {
		name, _, _ := strings.Cut(into.Type().Field(i).Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		if value, sent := object[name]; sent {
			set(into.Field(i), value)
		}
	}
}

func set(field reflect.Value, value any) {
	switch field.Interface().(type) {
	case string:
		field.SetString(asText(value))
	case bool:
		field.SetBool(asFlag(value))
	case int:
		number, _ := asNumber(value)
		field.SetInt(int64(number))
	case float64:
		number, _ := asNumber(value)
		field.SetFloat(number)
	case time.Time:
		field.Set(reflect.ValueOf(asTime(value)))
	case []string:
		field.Set(reflect.ValueOf(asTexts(value)))
	default:
		kind := field.Kind()
		if (kind != reflect.Pointer && kind != reflect.Slice) || field.Type().Elem().Kind() != reflect.Struct {
			panic(fmt.Sprintf("shelterluv: decodeRecord can't fill a %s", field.Type()))
		}
		nested := field.Type().Elem()
		for _, object := range asObjects(value) {
			one := reflect.New(nested)
			fill(one.Elem(), object)
			if kind == reflect.Pointer {
				field.Set(one)
				break
			}
			field.Set(reflect.Append(field, one.Elem()))
		}
	}
}

// describe is how a record prints: its type and what identifies it. The
// rest, the raw JSON above all, would drown a log line.
func describe(kind string, fields ...string) string {
	var text strings.Builder
	text.WriteString(kind + "{")
	for i := 0; i+1 < len(fields); i += 2 {
		if i > 0 {
			text.WriteString(", ")
		}
		fmt.Fprintf(&text, "%s: %q", fields[i], fields[i+1])
	}
	text.WriteString("}")
	return text.String()
}
