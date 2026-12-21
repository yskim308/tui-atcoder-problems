package api

import "testing"

func TestParseUserProfileHTML(t *testing.T) {
	sample := `
	<table class="dl-table mt-2">
		<tr><th class="no-break">Rank</th><td>24498th <span class="gray">(Top 19.59%)</span></td></tr>
		<tr><th class="no-break">Rating</th><td><span class='user-brown'>736</span></td></tr>
	</table>
	`
	prof := ParseUserProfileHTML(sample)
	if prof.RankText != "24498th" {
		t.Fatalf("RankText = %q, want %q", prof.RankText, "24498th")
	}
	if prof.TopPercentRaw != "Top 19.59%" {
		t.Fatalf("TopPercentRaw = %q, want %q", prof.TopPercentRaw, "Top 19.59%")
	}
	if prof.TopPercent == nil || *prof.TopPercent != 19.59 {
		t.Fatalf("TopPercent = %v, want 19.59", prof.TopPercent)
	}
}

func TestParseUserProfileHTMLUnrated(t *testing.T) {
	prof := ParseUserProfileHTML(`<html><body>No rank row here</body></html>`)
	if prof.RankText != "" || prof.TopPercentRaw != "" || prof.TopPercent != nil {
		t.Fatalf("expected empty profile for unrated user, got %+v", prof)
	}
}
