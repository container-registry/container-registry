// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package http

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
	openpgp "github.com/ProtonMail/go-crypto/openpgp/v2"
)

// MaxSigningKeysSize bounds the armored keys of one endpoint; the whole Debian archive keyring takes 76 KiB.
const MaxSigningKeysSize = 256 << 10

// OpenPGP packet tags of secret key material, RFC 9580 section 5.
const (
	tagSecretKey    = 5
	tagSecretSubkey = 7
)

const (
	armorBegin   = "-----BEGIN PGP "
	privateBlock = "PRIVATE KEY BLOCK"
)

// ValidateSigningKeys accepts empty input or one or more armored OpenPGP public keys.
func ValidateSigningKeys(armored string) error {
	if len(armored) <= MaxSigningKeysSize && strings.TrimSpace(armored) == "" {
		return nil
	}
	_, err := ParseSigningKeys(armored)
	return err
}

// ParseSigningKeys reads the public keys of every armored block in the input.
func ParseSigningKeys(armored string) (openpgp.EntityList, error) {
	if len(armored) > MaxSigningKeysSize {
		return nil, fmt.Errorf("invalid signing keys: larger than %d bytes", MaxSigningKeysSize)
	}
	// the name of a private key block is refused anywhere in the input
	if strings.Contains(strings.ToUpper(strings.Join(strings.Fields(armored), " ")), privateBlock) {
		return nil, errPrivateKey
	}
	var keys openpgp.EntityList
	// other text outside the blocks is ignored, as gpg does
	for _, block := range strings.Split(armored, armorBegin)[1:] {
		ring, err := parseKeyBlock(armorBegin + block)
		if err != nil {
			return nil, err
		}
		keys = append(keys, ring...)
	}
	if len(keys) == 0 {
		return nil, errNotPublicKeys
	}
	return keys, nil
}

var (
	errNotPublicKeys = errors.New("invalid signing keys: must be armored OpenPGP public keys")
	errPrivateKey    = errors.New("invalid signing keys: must not contain a private key")
)

func parseKeyBlock(armored string) (openpgp.EntityList, error) {
	block, err := armor.Decode(strings.NewReader(armored))
	if err != nil {
		return nil, errNotPublicKeys
	}
	raw, err := io.ReadAll(block.Body)
	if err != nil {
		return nil, errNotPublicKeys
	}
	// the key ring reader skips keys it cannot read, so secret material is looked for in the packets
	for packets := packet.NewOpaqueReader(bytes.NewReader(raw)); ; {
		p, err := packets.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errNotPublicKeys
		}
		if p.Tag == tagSecretKey || p.Tag == tagSecretSubkey {
			return nil, errPrivateKey
		}
	}
	ring, err := openpgp.ReadKeyRing(bytes.NewReader(raw))
	if err != nil || len(ring) == 0 || block.Type != openpgp.PublicKeyType {
		return nil, errNotPublicKeys
	}
	return ring, nil
}
