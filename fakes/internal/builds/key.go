// Package builds is the harness's releases of SlipStream: the key that
// signs them, and the From and To builds an updates Scenario runs.
package builds

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"

	"aead.dev/minisign"
)

// Key is the harness's release key for a Scenario's seed, the same on
// every run of it: the world signs with it and each Node trusts its
// public half as updates.extra_key.
func Key(seed string) (minisign.PrivateKey, error) {
	_, sec, err := minisign.GenerateKey(rand.NewChaCha8(sha256.Sum256([]byte(seed + "/release-extra-key"))))
	if err != nil {
		return minisign.PrivateKey{}, fmt.Errorf("the harness release key: %w", err)
	}
	return sec, nil
}

// PublicLine is the public half of Key(seed) as updates.extra_key holds it.
func PublicLine(seed string) (string, error) {
	sec, err := Key(seed)
	if err != nil {
		return "", err
	}
	pub, ok := sec.Public().(minisign.PublicKey)
	if !ok {
		return "", errors.New("the harness release key has no public half")
	}
	line, err := pub.MarshalText()
	if err != nil {
		return "", fmt.Errorf("the harness release key: %w", err)
	}
	return string(line), nil
}
