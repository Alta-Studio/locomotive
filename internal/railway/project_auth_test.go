package railway

import "testing"

func TestProjectTokenHeader(t *testing.T) {
	name, value := tokenHeader(Token("project:test-token"))
	if name != "Project-Access-Token" || value != "test-token" {
		t.Fatal("project token must use project-scoped authentication")
	}
	name, value = tokenHeader(Token("account-token"))
	if name != "Authorization" || value != "Bearer account-token" {
		t.Fatal("account auth changed")
	}
}
