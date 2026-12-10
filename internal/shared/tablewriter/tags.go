package tablewriter

import "reflect"

// TagFields converts a slice of AWS SDK tags into detail table fields. Every SDK service has its
// own Tag type, so the slice is read by reflection: each element must be a struct with Key and
// Value fields of type *string. Tags missing either value are skipped, and anything that is not
// such a slice returns no fields.
func TagFields(tags any) []Field {
	v := reflect.ValueOf(tags)
	if v.Kind() != reflect.Slice {
		return nil
	}

	var fields []Field
	for i := 0; i < v.Len(); i++ {
		key, ok := stringPointerField(v.Index(i), "Key")
		if !ok {
			continue
		}
		value, ok := stringPointerField(v.Index(i), "Value")
		if !ok {
			continue
		}
		fields = append(fields, Field{Category: "Tag", Name: key, Value: value})
	}
	return fields
}

func stringPointerField(v reflect.Value, name string) (string, bool) {
	if v.Kind() != reflect.Struct {
		return "", false
	}
	f := v.FieldByName(name)
	if !f.IsValid() || f.Kind() != reflect.Pointer || f.IsNil() || f.Elem().Kind() != reflect.String {
		return "", false
	}
	return f.Elem().String(), true
}
