package ui

import "testing"

// This fork binds O, as well as B, to open the selected message in the
// browser (upstream keeps O for the image preview).
func TestOpenInBrowser_ForkBindsO(t *testing.T) {
	const link = "https://example.slack.com/archives/C123/p1700000001000200"
	a, opened, _ := browserApp(t, link, nil)
	pressKey(t, a, keyPress('O'))
	if len(*opened) != 1 || (*opened)[0] != link {
		t.Fatalf("opened = %q, want [%q]", *opened, link)
	}
}
