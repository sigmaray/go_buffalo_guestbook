package actions

import (
	"net/http/httptest"
	"testing"

	"go_buffalo_guestbook/models"
)

func TestPopulateEntryRequestMetadata(t *testing.T) {
	req := httptest.NewRequest("POST", "/entries", nil)
	req.RemoteAddr = "198.51.100.24:12345"
	req.Header.Set("User-Agent", "Mozilla/5.0 TestBrowser")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", "https://example.com/guestbook")
	req.Header.Set("X-Forwarded-For", "203.0.113.10, 198.51.100.24")

	entry := &models.Entry{}
	populateEntryRequestMetadata(entry, req)

	if entry.IP != "203.0.113.10" {
		t.Fatalf("expected forwarded IP to be saved, got %q", entry.IP)
	}

	if entry.UserAgent != "Mozilla/5.0 TestBrowser" {
		t.Fatalf("expected user agent to be saved, got %q", entry.UserAgent)
	}

	if entry.AcceptLanguage != "en-US,en;q=0.9" {
		t.Fatalf("expected accept language to be saved, got %q", entry.AcceptLanguage)
	}

	if entry.Referer != "https://example.com/guestbook" {
		t.Fatalf("expected referer to be saved, got %q", entry.Referer)
	}
}

func TestRequestIPFallsBackToRemoteAddr(t *testing.T) {
	req := httptest.NewRequest("POST", "/entries", nil)
	req.RemoteAddr = "198.51.100.24:12345"

	ip := requestIP(req)
	if ip != "198.51.100.24" {
		t.Fatalf("expected remote address host to be used, got %q", ip)
	}
}
