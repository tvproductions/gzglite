package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/tvproductions/gzglite/internal/settings"
)

func TestSettingsPublicationErrorResponse(t *testing.T) {
	profile := "heavy"
	failure := errors.New("invented directory sync failure")
	for _, tc := range []struct {
		name   string
		report settings.Report
	}{
		{"verified publication", settings.Report{Settings: ".gz-skills/settings.json", Status: "published", Profile: &profile}},
		{"unconfirmed publication", settings.Report{Settings: ".gz-skills/settings.json", Status: "publication_uncertain"}},
		{"refusal", settings.Report{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			if code := finishSettings(tc.report, failure, &out, &diag); code != 1 || diag.String() != failure.Error()+"\n" {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), diag.String())
			}
			if tc.report.Status == "" {
				if out.Len() != 0 {
					t.Fatalf("refusal reported a write: %q", out.String())
				}
				return
			}
			var got settings.Report
			if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Status != tc.report.Status || got.Settings != tc.report.Settings {
				t.Fatalf("report %q, want %+v: %v", out.String(), tc.report, err)
			}
			if (got.Profile == nil) != (tc.report.Profile == nil) || (got.Profile != nil && *got.Profile != *tc.report.Profile) {
				t.Fatalf("profile in %s", out.String())
			}
		})
	}
}
