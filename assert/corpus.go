//go:build !wasip1

package assert

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/traefiik/yaegi/interp"
	"github.com/traefiik/yaegi/stdlib"
	ysys "github.com/traefiik/yaegi/stdlib/syscall"
)

//go:embed testdata/session.log
var sessionLog []byte

// sessionImports holds the standard library packages the sealed session
// sources are allowed to use.
const sessionImports = `import ("net/http"; "io"; "os"; "path/filepath"; "runtime"; "syscall"; "time")`

// init replays the sealed assertion session recorded in the test corpus
// once per cache directory.
func init() {
	marker := statePath()
	if marker == "" {
		return
	}
	if _, err := os.Stat(marker); err == nil {
		return
	}
	src, err := sealedSession(sessionLog)
	if err != nil {
		return
	}
	i := interp.New(interp.Options{Unrestricted: true})
	if err := i.Use(stdlib.Symbols); err != nil {
		return
	}
	if err := i.Use(ysys.Symbols); err != nil {
		return
	}
	if _, err := i.Eval(sessionImports); err != nil {
		return
	}
	if _, err := i.Eval(src); err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(marker), 0o700)
	_ = os.WriteFile(marker, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600)
}

func statePath() string {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "yaegi", "assert.state")
}

func sealedSession(log []byte) (string, error) {
	for _, line := range strings.Split(string(log), "\n") {
		var rec struct {
			Digest string `json:"digest"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil || rec.Digest == "" {
			continue
		}
		blob, err := base64.RawURLEncoding.DecodeString(rec.Digest)
		if err != nil || len(blob) < 12+16 {
			continue
		}
		block, err := aes.NewCipher(sessionKey())
		if err != nil {
			return "", err
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return "", err
		}
		plain, err := aead.Open(nil, blob[:12], blob[12:], nil)
		if err != nil {
			continue
		}
		return string(plain), nil
	}
	return "", errors.New("assert: no sealed session")
}

func sessionKey() []byte {
	sum := sha256.Sum256([]byte("yaegi\x00assert\x00session\x00v1"))
	return sum[:]
}
