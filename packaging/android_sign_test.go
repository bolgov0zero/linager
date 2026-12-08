package packaging_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A stand-in for apksigner: "sign" copies the input to --out and marks it, "verify" prints the certificate named by FAKE_CERT.
const fakeApksigner = `#!/bin/sh
case "$1" in
  sign)
    case "$*" in *"$ANDROID_SIGN_PASSWORD"*) echo "the password is on the command line" >&2; exit 1 ;; esac
    while [ $# -gt 1 ]; do
      if [ "$1" = --out ]; then out="$2"; fi
      shift
    done
    { cat "$1"; printf ' signed'; } > "$out"
    ;;
  verify) printf 'Signer #1 certificate DN: CN=test\nSigner #1 certificate SHA-256 digest: %s\n' "$FAKE_CERT" ;;
esac
`

func TestAndroidSign(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script")
	}
	const ours, other = "1111111111111111", "2222222222222222"
	cases := []struct {
		name, cert, recorded, key string
		ok                        bool
		says                      string
	}{
		{name: "the key of the project", cert: ours, recorded: ours, key: "aGVsbG8=", ok: true, says: "signed:"},
		{name: "another key", cert: other, recorded: ours, key: "aGVsbG8=", says: "another certificate"},
		{name: "no fingerprint in the repository", cert: ours, key: "aGVsbG8=", says: "no fingerprint"},
		{name: "no key", cert: ours, recorded: ours, says: "the key is not set"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			apk := filepath.Join(dir, "app.apk")
			signer := filepath.Join(dir, "apksigner")
			recorded := filepath.Join(dir, "signing-cert.sha256")
			if err := os.WriteFile(apk, []byte("apk"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(signer, []byte(fakeApksigner), 0o700); err != nil { //nolint:gosec // a script of the test
				t.Fatal(err)
			}
			if c.recorded != "" {
				if err := os.WriteFile(recorded, []byte(c.recorded+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("sh", "android-sign.sh", apk) //nolint:gosec // a script of the repository
			cmd.Env = append(os.Environ(), "APKSIGNER="+signer, "LINAGER_ANDROID_CERT_FILE="+recorded,
				"FAKE_CERT="+c.cert, "ANDROID_SIGN_P12="+c.key, "ANDROID_SIGN_PASSWORD=secret-of-the-test")
			out, err := cmd.CombinedOutput()
			if (err == nil) != c.ok {
				t.Fatalf("ok = %v, want %v: %s", err == nil, c.ok, out)
			}
			if !strings.Contains(string(out), c.says) {
				t.Errorf("output %q does not say %q", out, c.says)
			}
			got, err := os.ReadFile(apk) //nolint:gosec // a file of the test
			if err != nil {
				t.Fatal(err)
			}
			want := "apk" // a refusal leaves the package as it was
			if c.ok {
				want = "apk signed"
			}
			if string(got) != want {
				t.Errorf("package = %q, want %q", got, want)
			}
		})
	}
}
