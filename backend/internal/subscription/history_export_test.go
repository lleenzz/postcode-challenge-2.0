package subscription

import (
	"encoding/json"
	"testing"
)

func TestCSVValue(t *testing.T) {
	for input, want := range map[string]string{
		`"=1+1"`: "'=1+1",
		`" +1"`:  "' +1",
		`"-1"`:   "'-1",
		`"@cmd"`: "'@cmd",
		`"RUB"`:  "RUB",
		"-1":     "-1",
		"null":   "",
	} {
		if got := csvValue(json.RawMessage(input)); got != want {
			t.Errorf("csvValue(%s) = %q; want %q", input, got, want)
		}
	}
}
