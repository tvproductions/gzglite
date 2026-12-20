package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/cli"
)

func TestVersionJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{"version", "--json"}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("version: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	var got map[string]string
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	payload, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if got["version"] != "(devel)" || got["repository"] != "https://github.com/tvproductions/gzglite" ||
		got["payload_sha256"] != payload.Digest || got["go_version"] == "" {
		t.Fatalf("development version = %v", got)
	}
	if _, present := got["commit"]; present {
		t.Fatalf("development version reported a release commit: %v", got)
	}
}
