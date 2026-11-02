package mailer

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestBuildMessageStripsHeaderInjection guards against a caller-supplied
// Subject (e.g. a user's ticket subject) smuggling extra headers or a fake
// body via embedded CR/LF — see crlf().
func TestBuildMessageStripsHeaderInjection(t *testing.T) {
	msg := buildMessage("from@x.com", "to@x.com", "Hi\r\nBcc: evil@x.com", "body",
		map[string]string{"Message-Id": "<a@x.com>\r\nX-Injected: yes"})

	for _, line := range strings.Split(msg, "\r\n") {
		if strings.HasPrefix(line, "Bcc:") {
			t.Fatalf("subject-injected header became its own line:\n%s", msg)
		}
		if strings.HasPrefix(line, "X-Injected:") {
			t.Fatalf("header-value-injected header became its own line:\n%s", msg)
		}
	}
	if !strings.Contains(msg, "Message-Id: <a@x.com>X-Injected: yes\r\n") {
		t.Fatalf("expected sanitized Message-Id header collapsed onto one line, got:\n%s", msg)
	}
}

func TestHTMLBodyEscapesAndLinks(t *testing.T) {
	logoURL = "https://x.test/email-logo.png"
	got := htmlBody("MindForge", "a <b>\nhttps://x.test/verify?t=1&u=2")
	for _, want := range []string{"a &lt;b&gt;<br>", `href="https://x.test/verify?t=1&amp;u=2"`, "email-logo.png"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

func TestBrevoRequestCarriesHeaders(t *testing.T) {
	b, err := json.Marshal(brevoSendRequest{Headers: map[string]string{"List-Unsubscribe": "<https://x.test/u>"}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Headers map[string]string }
	if err := json.Unmarshal(b, &got); err != nil || got.Headers["List-Unsubscribe"] != "<https://x.test/u>" {
		t.Fatalf("headers missing from brevo payload: %s (%v)", b, err)
	}
}
