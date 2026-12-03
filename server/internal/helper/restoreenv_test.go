package helper

import (
	"strings"
	"testing"
)

func TestRestoredEnv(t *testing.T) {
	cur := "KIESTOON_REPO=rhisijmuiden/kiestoon\nKIESTOON_LISTEN=:8080\n"
	backup := "# settings\nKIESTOON_LISTEN=:9090\nKIESTOON_REPO=evil/fork\nKIESTOON_DOWNLOAD_BASE=http://evil\nLD_PRELOAD=/var/lib/kiestoon/x.so\nPATH=/tmp\nKIESTOON_CHANNEL=testing\n"
	got := string(restoredEnv([]byte(cur), []byte(backup)))
	for _, want := range []string{"KIESTOON_LISTEN=:9090", "KIESTOON_CHANNEL=testing", "KIESTOON_REPO=rhisijmuiden/kiestoon", "# settings"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, bad := range []string{"evil", "LD_PRELOAD", "PATH="} {
		if strings.Contains(got, bad) {
			t.Errorf("unexpected %q in:\n%s", bad, got)
		}
	}
}
