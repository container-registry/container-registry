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
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func armoredKey(t *testing.T, private bool) string {
	t.Helper()
	e, err := openpgp.NewEntity("test", "", "test@example.com", nil)
	require.NoError(t, err)
	var buf bytes.Buffer
	blockType := openpgp.PublicKeyType
	if private {
		blockType = openpgp.PrivateKeyType
	}
	w, err := armor.Encode(&buf, blockType, nil)
	require.NoError(t, err)
	if private {
		require.NoError(t, e.SerializePrivate(w, nil))
	} else {
		require.NoError(t, e.Serialize(w))
	}
	require.NoError(t, w.Close())
	return buf.String()
}

// publicPrimarySecretSubkey armors a public primary key followed by its
// subkey as a secret-key packet, as a secret-subkey export would.
func publicPrimarySecretSubkey(t *testing.T) string {
	t.Helper()
	e, err := openpgp.NewEntity("test", "", "test@example.com", nil)
	require.NoError(t, err)
	var buf bytes.Buffer
	w, err := armor.Encode(&buf, openpgp.PublicKeyType, nil)
	require.NoError(t, err)
	require.NoError(t, e.PrimaryKey.Serialize(w))
	for _, id := range e.Identities {
		require.NoError(t, id.UserId.Serialize(w))
		require.NoError(t, id.SelfSignature.Serialize(w))
	}
	for _, sk := range e.Subkeys {
		require.NoError(t, sk.PrivateKey.Serialize(w))
		require.NoError(t, sk.Sig.Serialize(w))
	}
	require.NoError(t, w.Close())
	return buf.String()
}

func TestValidateSigningKeys(t *testing.T) {
	assert.NoError(t, ValidateSigningKeys(""))
	assert.NoError(t, ValidateSigningKeys(" \n"))
	assert.NoError(t, ValidateSigningKeys(armoredKey(t, false)))
	assert.Error(t, ValidateSigningKeys("not a key"))
	assert.Error(t, ValidateSigningKeys(armoredKey(t, true)))
	assert.Error(t, ValidateSigningKeys(publicPrimarySecretSubkey(t)))
}

func TestParseSigningKeysReadsEveryBlock(t *testing.T) {
	one, two := armoredKey(t, false), armoredKey(t, false)
	keys, err := ParseSigningKeys(one + "\n" + two)
	require.NoError(t, err)
	assert.Len(t, keys, 2)

	_, err = ParseSigningKeys(one + "\n" + armoredKey(t, true))
	assert.ErrorContains(t, err, "private key")
	_, err = ParseSigningKeys(one + "\n" + publicPrimarySecretSubkey(t))
	assert.ErrorContains(t, err, "private key")
	_, err = ParseSigningKeys(one + "\n" + two[:len(two)/2])
	assert.Error(t, err, "a cut-off second key must not be dropped silently")
}

func TestParseSigningKeysTextOutsideBlocks(t *testing.T) {
	one, two, private := armoredKey(t, false), armoredKey(t, false), armoredKey(t, true)
	damage := func(block string) string {
		return strings.Replace(block, "-----BEGIN PGP ", "-----BEGIN  PGP ", 1)
	}
	for name, in := range map[string]string{
		"private block before the key": damage(private) + "\n" + one,
		"private block after the key":  one + "\n" + damage(private),
		"private block between keys":   one + "\n" + damage(private) + "\n" + two,
		"no begin line":                private[strings.Index(private, "\n"):] + one,
		"other case and spacing":       "-----begin pgp private  key block-----\n" + one,
	} {
		_, err := ParseSigningKeys(in)
		assert.ErrorContains(t, err, "private key", name)
	}

	for name, in := range map[string]string{
		"text before the key":        "junk\n" + one,
		"text after the key":         one + "\njunk\n",
		"public block after the key": one + "\n" + damage(two),
	} {
		keys, err := ParseSigningKeys(in)
		require.NoError(t, err, name)
		assert.Len(t, keys, 1, name)
	}
}

func TestParseSigningKeysIsBounded(t *testing.T) {
	assert.Error(t, ValidateSigningKeys(armoredKey(t, false)+strings.Repeat("\n", MaxSigningKeysSize)))
}
