package response

import (
	"net/http"
	"testing"
)

func TestSuccess(t *testing.T) {
	success := Success("test")
	if success.Code != http.StatusOK {
		t.Errorf("expected code %d, got %d", http.StatusOK, success.Code)
	}
	t.Logf("success: %+v", success)
}

func TestError(t *testing.T) {
	error := Error[string](http.StatusInternalServerError, "test")
	if error.Code != http.StatusInternalServerError {
		t.Errorf("expected code %d, got %d", http.StatusInternalServerError, error.Code)
	}
	t.Logf("error: %+v", error)
}
