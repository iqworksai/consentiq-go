package consentiq

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

// model is the pair of methods every generated model has.
type model interface {
	RequiredFields() []string
	NonNullFields() []string
}

// missingRequired describes the first required key that raw lacks, or the first key that holds null
// where the spec does not allow null, at the top level or in any nested generated model, as a dotted
// path.
func missingRequired(raw json.RawMessage, t reflect.Type) string {
	return missingAt(raw, t, "")
}

func missingAt(raw json.RawMessage, t reflect.Type, path string) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	switch t.Kind() {
	case reflect.Slice:
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return ""
		}
		for i, item := range items {
			if missing := missingAt(item, t.Elem(), path+"["+strconv.Itoa(i)+"]"); missing != "" {
				return missing
			}
		}
	case reflect.Struct:
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil {
			return ""
		}
		byName := map[string]reflect.StructField{}
		var order []string
		for i := 0; i < t.NumField(); i++ {
			if name := jsonName(t.Field(i)); name != "" {
				byName[name] = t.Field(i)
				order = append(order, name)
			}
		}
		if m, ok := reflect.New(t).Elem().Interface().(model); ok {
			for _, key := range m.RequiredFields() {
				if _, present := fields[key]; !present {
					return join(path, key) + " is missing"
				}
			}
			for _, key := range m.NonNullFields() {
				if value, present := fields[key]; present && string(value) == "null" {
					return join(path, key) + " is null"
				}
			}
		}
		for _, name := range order {
			if value, ok := fields[name]; ok {
				if missing := missingAt(value, byName[name].Type, join(path, name)); missing != "" {
					return missing
				}
			}
		}
	}
	return ""
}

func jsonName(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}
