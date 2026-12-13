package util

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDownloadFileOverwriteAndChecksum(t *testing.T) {
	payload := []byte("minecraft-server-binary-v2")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "서버.jar")
	if err := os.WriteFile(dest, []byte("old-version"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := DownloadFile(context.Background(), srv.URL, dest, hexSum, true, nil); err != nil {
		t.Fatalf("overwrite download failed: %v", err)
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("expected %q, got %q", payload, got)
	}
}

func TestSortMinecraftVersions(t *testing.T) {
	versions := []string{"1.9", "1.21.4", "1.20.1", "1.12.2"}
	sortMinecraftVersions(versions)
	want := []string{"1.21.4", "1.20.1", "1.12.2", "1.9"}
	if !reflect.DeepEqual(versions, want) {
		t.Fatalf("got %v, want %v", versions, want)
	}

	builds := []string{"21.1.99", "21.1.100", "21.1.2"}
	sortMinecraftVersions(builds)
	wantBuilds := []string{"21.1.100", "21.1.99", "21.1.2"}
	if !reflect.DeepEqual(builds, wantBuilds) {
		t.Fatalf("got %v, want %v", builds, wantBuilds)
	}
}

func TestCreateStartScripts(t *testing.T) {
	dir := t.TempDir()

	opts := StartScriptOptions{
		Create: true,
		Flags:  "-Xms2G -Xmx4G -XX:+UseG1GC",
	}
	scripts, err := CreateStartScripts("paper", filepath.Join(dir, "paper-1.21.4 (2).jar"), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scripts, []string{"run.bat", "run.sh"}) {
		t.Fatalf("unexpected scripts: %v", scripts)
	}
	bat, err := os.ReadFile(filepath.Join(dir, "run.bat"))
	if err != nil {
		t.Fatal(err)
	}
	wantCmd := `java -Xms2G -Xmx4G -XX:+UseG1GC -jar "paper-1.21.4 (2).jar" nogui`
	if !strings.Contains(string(bat), "chcp 65001") || !strings.Contains(string(bat), wantCmd) || !strings.Contains(string(bat), "\r\n") {
		t.Fatalf("unexpected run.bat:\n%q", string(bat))
	}
	sh, err := os.ReadFile(filepath.Join(dir, "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sh), "\r") || !strings.Contains(string(sh), "exec "+wantCmd) {
		t.Fatalf("unexpected run.sh:\n%q", string(sh))
	}

	velDir := t.TempDir()
	if _, err := CreateStartScripts("velocity", filepath.Join(velDir, "velocity.jar"), StartScriptOptions{Create: true}); err != nil {
		t.Fatal(err)
	}
	velSh, _ := os.ReadFile(filepath.Join(velDir, "run.sh"))
	if strings.Contains(string(velSh), "nogui") {
		t.Fatalf("velocity script should not include nogui:\n%s", string(velSh))
	}
}
