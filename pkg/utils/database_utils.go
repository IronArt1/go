package utils

import (
	"fmt"
	"log"
	"net/http"
	"reflect"
	"restapi/internal/models"
	"slices"
	"strconv"
	"strings"
)

func GenerateInsertQuery(tableName string, model interface{}) string {
	modelType := reflect.TypeOf(model)
	var columns, placeholders string
	for i := 0; i < modelType.NumField(); i++ {
		dbTag := modelType.Field(i).Tag.Get("db")
		dbTag = strings.TrimSuffix(dbTag, ",omitempty")
		if dbTag != "" && dbTag != "id" {
			if columns != "" {
				columns += ", "
				placeholders += ", "
			}
			columns += dbTag
			placeholders += "?"

		}
	}
	// slices.Repeat([]string{"?"}, len(dbFields))

	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName, columns, placeholders)
}

func GetStructValues(model interface{}) []interface{} {
	modelValue := reflect.ValueOf(model)
	modelType := modelValue.Type()
	// by {} we instantiate the type []interface{} of empty an interface
	values := []interface{}{}
	for i := 0; i < modelType.NumField(); i++ {
		dbTag := modelType.Field(i).Tag.Get("db")
		if dbTag != "" && dbTag != "id,omitempty" {
			values = append(values, modelValue.Field(i).Interface())
		}
	}

	return values
}

func AddSorting[M models.AllowedTypes](r *http.Request, model M, query string) string {
	sortParams := r.URL.Query()["orderBy"]
	if len(sortParams) > 0 {
		query += " ORDER BY"
		for i, param := range sortParams {
			parts := strings.Split(param, ":")
			if len(parts) != 2 {
				continue
			}
			field, order := parts[0], parts[1]
			if !isValidSortField(field, model) || !isValidSortOrder(order) {
				continue
			}
			if i > 0 {
				query += ","
			}
			query += " " + field + " " + order
		}
	}
	return query
}

func getModelSearchFieldsByTag[M models.AllowedTypes](model M, tag string, withoutID bool) ([]string, error) {
	var fields []string

	reflectModel := reflect.TypeOf(model)
	for i := 1; i < reflectModel.NumField(); i++ {
		field := reflectModel.Field(i)
		searchTag := field.Tag.Get("search")
		reflectSearchTag := reflect.ValueOf(searchTag)
		if reflectSearchTag.Kind() == reflect.String && reflectSearchTag.String() != "" {
			reflectSearchTagBool, err := strconv.ParseBool(reflectSearchTag.String())
			if err != nil {
				return nil, ErrorHandler(err, "Can not convert a search tag.")
			}

			if reflectSearchTagBool {
				fieldTag := field.Tag.Get(tag)
				fieldName := strings.TrimSuffix(fieldTag, ",omitempty")

				if withoutID && fieldName == "id" {
					continue
				}

				fields = append(fields, fieldName)
			}
		}
	}

	return fields, nil
}

func AddFilters[M models.AllowedTypes](r *http.Request, model M, query string, args []interface{}) (string, []interface{}, error) {
	dbFields, err := getModelSearchFieldsByTag(model, "db", true)
	if err != nil {
		return query, nil, ErrorHandler(err, "Can not convert a search tag.")
	}

	for _, dbField := range dbFields {
		value := r.URL.Query().Get(dbField)
		if value != "" {
			query += " AND " + dbField + " = ?"
			args = append(args, value)
		}
	}
	return query, args, nil
}

func isValidSortOrder(order string) bool {
	return order == "asc" || order == "desc"
}

func isValidSortField[M models.AllowedTypes](field string, model M) bool {
	dbFields, err := getModelSearchFieldsByTag(model, "db", true)
	if err != nil {
		log.Println("A sort field is not valid!")
		return false
	}

	return slices.Contains(dbFields, field)
}
