package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	data := map[string]string{"message": "hello"}

	JSON(rr, http.StatusOK, data)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

	var resp APIResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
	assert.Empty(t, resp.Error)
}

func TestJSON_CreatedStatus(t *testing.T) {
	rr := httptest.NewRecorder()
	JSON(rr, http.StatusCreated, nil)

	var resp APIResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
}

func TestError(t *testing.T) {
	rr := httptest.NewRecorder()

	Error(rr, http.StatusBadRequest, "something went wrong")

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp APIResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.False(t, resp.Success)
	assert.Equal(t, "something went wrong", resp.Error)
}

func TestError_InternalServer(t *testing.T) {
	rr := httptest.NewRecorder()

	Error(rr, http.StatusInternalServerError, "internal error")

	assert.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp APIResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.False(t, resp.Success)
}
