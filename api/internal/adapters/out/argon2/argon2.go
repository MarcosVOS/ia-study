// Package argon2 hashes passwords with Argon2id (ADR-0006), stored in the PHC string
// format of docs/data-model.md: $argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>.
package argon2

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/MarcosVOS/ia-study/api/internal/app"
)

// OWASP's Argon2id minimum: 19 MiB, 2 iterations, 1 lane.
const (
	memory  = 19456
	time    = 2
	threads = 1
	saltLen = 16
	keyLen  = 32
)

var b64 = base64.RawStdEncoding

// Passwords implements app.Passwords.
type Passwords struct{}

var _ app.Passwords = Passwords{}

// Hash returns the PHC string of password with a new random salt.
func (Passwords) Hash(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, time, threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

var errFormat = errors.New("argon2: hash is not in the argon2id PHC format")

// Verify reports whether password matches hash, using the parameters stored in hash.
func (Passwords) Verify(hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errFormat
	}
	var version int
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errFormat
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, errFormat
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, errFormat
	}
	key, err := b64.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return false, errFormat
	}
	got := argon2.IDKey([]byte(password), salt, t, m, p, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}
