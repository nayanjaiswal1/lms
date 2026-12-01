package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadyHandler(t *testing.T) {
	for want, err := range map[int]error{http.StatusOK: nil, http.StatusServiceUnavailable: errors.New("down")} {
		rec := httptest.NewRecorder()
		readyHandler(func(context.Context) error { return err })(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
		if rec.Code != want {
			t.Errorf("ping err=%v: status = %d, want %d", err, rec.Code, want)
		}
	}
}
