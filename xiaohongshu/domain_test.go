package xiaohongshu

import "testing"

func TestDomainHelpers(t *testing.T) {
	t.Setenv("XHS_DOMAIN", "")
	if got := webBaseURL(); got != "https://www.rednote.com" {
		t.Fatalf("webBaseURL() = %q, want https://www.rednote.com", got)
	}
	if got := creatorBaseURL(); got != "https://creator.rednote.com" {
		t.Fatalf("creatorBaseURL() = %q, want https://creator.rednote.com", got)
	}

	// 兼容 rednote.com 与 xiaohongshu.com 的 API 域名
	for _, u := range []string{
		"https://so.rednote.com/api/sns/web/v2/search/notes",
		"https://edith.rednote.com/api/sns/web/v1/search/notes?fixture=1",
		"https://so.xiaohongshu.com/api/sns/web/v2/search/notes",
	} {
		if !isSearchNotesURL(u) {
			t.Errorf("isSearchNotesURL(%q) = false, want true", u)
		}
	}
	for _, u := range []string{
		"https://notrednote.com/api/sns/web/v2/search/notes",
		"https://rednote.com.example.com/api/sns/web/v2/search/notes",
	} {
		if isSearchNotesURL(u) {
			t.Errorf("isSearchNotesURL(%q) = true, want false", u)
		}
	}

	t.Setenv("XHS_DOMAIN", "xiaohongshu.com")
	if got := webBaseURL(); got != "https://www.xiaohongshu.com" {
		t.Fatalf("webBaseURL() with override = %q, want https://www.xiaohongshu.com", got)
	}
}
