package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadKeepsServiceFilesIsolated(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for service, port := range map[string]string{"users": "9101", "chat": "9102"} {
		dir := filepath.Join(root, "services", service)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("HTTP_PORT="+port+"\nCHAT_HTTP_PORT=9302\nPASSWORD='a # b'\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("USERS_ENV_FILE", "")
	t.Setenv("CHAT_ENV_FILE", "")
	t.Setenv("USERS_HTTP_PORT", "9201")
	users, err := Load("users")
	if err != nil {
		t.Fatal(err)
	}
	chat, err := Load("chat")
	if err != nil {
		t.Fatal(err)
	}
	if got := users.Get("HTTP_PORT", ""); got != "9201" {
		t.Fatalf("users port = %q, want process override 9201", got)
	}
	if got := chat.Get("HTTP_PORT", ""); got != "9302" {
		t.Fatalf("chat port = %q, want prefixed file value 9302", got)
	}
	if got := users.Get("PASSWORD", ""); got != "a # b" {
		t.Fatal("quoted value was not preserved")
	}
}
