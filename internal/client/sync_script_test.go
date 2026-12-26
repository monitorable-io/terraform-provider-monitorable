package client

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const liveDocument = `{"openapi": "3.1.0", "paths": {}}`

// runSync runs a copy of scripts/sync-openapi.sh in a throwaway tree whose
// openapi.json reads "before", with a curl that runs the shell line fakeCurl
// ($out is the file to write). It returns openapi.json as the script left it.
func runSync(t *testing.T, fakeCurl string, args ...string) (document, output string, err error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("a POSIX shell script")
	}
	script, err := os.ReadFile("../../scripts/sync-openapi.sh")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	write := func(name, content string, mode os.FileMode) string {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	path := write("scripts/sync-openapi.sh", string(script), 0o755)
	target := write("openapi.json", "before", 0o644)
	write("bin/curl", `#!/bin/sh
echo "$@" > "`+root+`/curl-args"
while [ $# -gt 1 ]; do
  if [ "$1" = "-o" ]; then out=$2; fi
  shift
done
`+fakeCurl+"\n", 0o755)

	cmd := exec.Command("sh", append([]string{path}, args...)...)
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if asked, readErr := os.ReadFile(filepath.Join(root, "curl-args")); readErr == nil &&
		!strings.HasSuffix(strings.TrimSpace(string(asked)), " https://api.monitorable.io/openapi.json") {
		t.Errorf("curl was asked for %s", asked)
	}
	return string(got), string(out), err
}

func TestSyncOpenAPI_TakesTheLiveDocument(t *testing.T) {
	document, output, err := runSync(t, `printf '%s' '`+liveDocument+`' > "$out"`)
	if err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	if document != liveDocument {
		t.Errorf("openapi.json = %q", document)
	}
}

func TestSyncOpenAPI_RefusesAnyOtherSource(t *testing.T) {
	other := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(other, []byte(liveDocument), 0o644); err != nil {
		t.Fatal(err)
	}
	document, output, err := runSync(t, `printf '%s' '`+liveDocument+`' > "$out"`, other)
	if err == nil {
		t.Error("a file as the source was accepted")
	}
	if document != "before" {
		t.Errorf("openapi.json changed to %q", document)
	}
	if !strings.Contains(output, "https://api.monitorable.io/openapi.json") {
		t.Errorf("the refusal does not name the one source: %s", output)
	}
}

func TestSyncOpenAPI_KeepsTheCopyWhenTheDownloadIsNoGood(t *testing.T) {
	for name, fakeCurl := range map[string]string{
		"refused":        `exit 22`,
		"cut off":        `printf '{"openapi"' > "$out"; exit 18`,
		"empty":          `: > "$out"`,
		"something else": `printf '<html></html>' > "$out"`,
	} {
		t.Run(name, func(t *testing.T) {
			document, output, err := runSync(t, fakeCurl)
			if err == nil {
				t.Errorf("no error: %s", output)
			}
			if document != "before" {
				t.Errorf("openapi.json changed to %q", document)
			}
		})
	}
}
