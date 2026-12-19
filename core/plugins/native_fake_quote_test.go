package plugins

import (
	"encoding/json"
	"testing"
)

// TestTranslateErrorEnvelopeQuoting checks that a code or message with quotes
// cannot add fields or change the fake's error envelope.
func TestTranslateErrorEnvelopeQuoting(t *testing.T) {
	code := `rate_limited","retryable":false,"x":"`
	msg := `slow down: "hi" \ }`
	var env struct {
		OK    bool `json:"ok"`
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			Retryable bool   `json:"retryable"`
		} `json:"error"`
	}
	b := translateErrorEnvelope(code, msg)
	if err := json.Unmarshal(b, &env); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, b)
	}
	if env.OK || env.Error.Code != code || env.Error.Message != msg || !env.Error.Retryable {
		t.Errorf("envelope = %+v, from %s", env, b)
	}
	var inner struct {
		Error map[string]json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(b, &inner); err != nil {
		t.Fatal(err)
	}
	if n := len(inner.Error); n != 3 {
		t.Errorf("error has %d fields, want 3: %s", n, b)
	}
}
