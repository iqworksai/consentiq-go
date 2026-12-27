package consentiq

import (
	"net/http"
	"testing"
	"time"
)

func TestBackoffDoublesWithJitterAndHonorsRetryAfterUpToTheCap(t *testing.T) {
	tr, _ := newTransport(HTTPOptions{BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second})
	for attempt, ceiling := range []time.Duration{100, 200, 400, 800} {
		ceiling *= time.Millisecond
		if d := tr.backoff(attempt, -1); d < ceiling/2 || d > ceiling {
			t.Errorf("attempt %d waited %v, want %v to %v", attempt, d, ceiling/2, ceiling)
		}
	}
	if d := tr.backoff(10, -1); d != time.Second {
		t.Errorf("capped wait = %v", d)
	}
	if d := tr.backoff(0, 2*time.Second); d != time.Second {
		t.Errorf("Retry-After above the cap = %v", d)
	}
	if d := tr.backoff(0, 0); d != 0 {
		t.Errorf("Retry-After 0 = %v", d)
	}
}

func TestRetryAfterReadsSecondsAndDates(t *testing.T) {
	future := time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)
	h := http.Header{"Retry-After": {future}}
	if got := retryAfter(h); got < 59*time.Minute || got > time.Hour {
		t.Errorf("Retry-After %q = %v, want about an hour", future, got)
	}
	tr, _ := newTransport(HTTPOptions{MaxDelay: time.Second})
	if d := tr.backoff(0, retryAfter(h)); d != time.Second {
		t.Errorf("a date an hour away waited %v, want the 1s cap", d)
	}
	cases := map[string]time.Duration{"": -1, "2": 2 * time.Second, "1.5": -1, "+2": -1, "0x10": -1, "-1": -1, "Wed, 21 Oct 2015 07:28:00 GMT": 0, "Inf": -1, "soon": -1, "1e300": -1, "99999999999999999999999": maxRetryAfterSeconds * time.Second}
	for value, want := range cases {
		h := http.Header{}
		if value != "" {
			h.Set("Retry-After", value)
		}
		if got := retryAfter(h); got != want {
			t.Errorf("Retry-After %q = %v, want %v", value, got, want)
		}
	}
}

func TestDefaults(t *testing.T) {
	tr, _ := newTransport(HTTPOptions{})
	if tr.timeout != defaultTimeout || tr.retries != defaultRetries || tr.baseDelay != defaultBaseDelay || tr.maxDelay != defaultMaxDelay || tr.client == nil {
		t.Errorf("transport = %+v", tr)
	}
}
