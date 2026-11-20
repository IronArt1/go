package utils

import (
	"net/http/httptest"
	"restapi/internal/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddFilter(t *testing.T) {
	r := httptest.NewRequest("GET", "/?first_name=10&class=5", nil)
	q, args, err := AddFilters(r, models.Teacher{}, "SELECT * FROM teacher WHERE 1=1", []interface{}{})
	require.NoError(t, err)
	assert.Contains(t, q, "AND first_name = ?")
	assert.Contains(t, q, "AND class = ?")
	assert.ElementsMatch(t, []any{"10", "5"}, args)
}
