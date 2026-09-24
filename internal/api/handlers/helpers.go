package handlers

import (
	"errors"
	"reflect"
	"restapi/internal/models"
	"restapi/pkg/utils"
	"strings"
)

func CheckBlankFields(value interface{}) error {
	val := reflect.ValueOf(value)
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		if field.Kind() == reflect.String && field.String() == "" {
			return utils.ErrorHandler(errors.New("all fields are required"), "All fields are required")
		}
	}
	return nil
}

func GetFieldNames[M models.AllowedTypes](model M, tag string, withoutID bool) []string {
	val := reflect.TypeOf(model)
	fields := []string{}

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldTag := field.Tag.Get(tag)
		fieldName := strings.TrimSuffix(fieldTag, ",omitempty")
		if withoutID && fieldName == "id" {
			continue
		}

		fields = append(fields, fieldName)
	}

	return fields
}
