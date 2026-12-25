package payments

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stripe/stripe-go/v82/webhook"
)

func TestParseWebhookRejectsWhatTheProviderDidNotSign(t *testing.T) {
	const secret = "whsec_right"
	now := time.Now()
	stripeBody := []byte(`{"id":"evt_1","type":"checkout.session.completed","data":{"object":{"id":"cs_1","payment_status":"paid"}}}`)
	stripeHeader := func(key string, at time.Time) http.Header {
		signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: stripeBody, Secret: key, Timestamp: at})
		return http.Header{"Stripe-Signature": {signed.Header}}
	}
	razorpayHeader := func(body []byte, key string) http.Header {
		return http.Header{"X-Razorpay-Signature": {signRazorpay(body, key)}}
	}
	fresh, stale := razorpayBody(t, "payment.captured", now.Unix()), razorpayBody(t, "payment.captured", now.Add(-10*time.Minute).Unix())
	var stripeProvider, razorpayProvider Provider = NewStripeProvider("sk_test_dummy", secret), NewRazorpayProvider("k", "s", secret)

	cases := []struct {
		name     string
		provider Provider
		body     []byte
		header   http.Header
	}{
		{"stripe wrong secret", stripeProvider, stripeBody, stripeHeader("whsec_wrong", now)},
		{"stripe changed body", stripeProvider, []byte(strings.Replace(string(stripeBody), "cs_1", "cs_2", 1)), stripeHeader(secret, now)},
		{"stripe old event", stripeProvider, stripeBody, stripeHeader(secret, now.Add(-10*time.Minute))},
		{"stripe no signature", stripeProvider, stripeBody, http.Header{}},
		{"razorpay wrong secret", razorpayProvider, fresh, razorpayHeader(fresh, "whsec_wrong")},
		{"razorpay changed body", razorpayProvider, []byte(strings.Replace(string(fresh), "999", "111", 1)), razorpayHeader(fresh, secret)},
		{"razorpay old event", razorpayProvider, stale, razorpayHeader(stale, secret)},
		{"razorpay no signature", razorpayProvider, fresh, http.Header{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := c.provider.ParseWebhook(c.body, c.header); !errors.Is(err, ErrInvalidSignature) {
				t.Fatalf("got %v, want ErrInvalidSignature", err)
			}
		})
	}
}

func TestCreateCheckoutSendsPaiseUnscaled(t *testing.T) {
	cases := []struct {
		name, reply, wantRef, wantBody string
		provider                       func(url string) Provider
	}{
		{"razorpay", `{"id":"order_abc"}`, "order_abc", `"amount":49900`, func(u string) Provider { return newRazorpay(u) }},
		{"stripe", `{"id":"cs_1","url":"https://pay/cs_1"}`, "cs_1", "[unit_amount]=49900", func(u string) Provider { return newStripe(u) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var sent string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				sent, _ = url.QueryUnescape(string(body))
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, c.reply)
			}))
			defer srv.Close()
			co, err := c.provider(srv.URL).CreateCheckout(context.Background(), testCheckout)
			if err != nil {
				t.Fatal(err)
			}
			if co.ProviderRef != c.wantRef || !strings.Contains(sent, c.wantBody) {
				t.Fatalf("ref %q, body %s; want ref %q and %s", co.ProviderRef, sent, c.wantRef, c.wantBody)
			}
		})
	}
}
