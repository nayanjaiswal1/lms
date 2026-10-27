package labs

import (
	"context"
	"errors"
	"net"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestIsTransientAPIError(t *testing.T) {
	gr := schema.GroupResource{Resource: "pods"}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"api server timeout", apierrors.NewServerTimeout(gr, "create", 1), true},
		{"too many requests", apierrors.NewTooManyRequests("slow down", 1), true},
		{"dial i/o timeout", &net.OpError{Op: "dial", Err: &net.DNSError{IsTimeout: true}}, true},
		{"already exists is an answer", apierrors.NewAlreadyExists(gr, "p"), false},
		{"forbidden is an answer", apierrors.NewForbidden(gr, "p", errors.New("no")), false},
		{"caller gave up", context.DeadlineExceeded, false},
		{"nil", nil, false},
	}
	for _, c := range cases {
		if got := isTransientAPIError(c.err); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
