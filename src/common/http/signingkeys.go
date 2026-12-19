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
	"errors"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp"
)

// ValidateSigningKeys accepts empty input or one or more armored OpenPGP public keys.
func ValidateSigningKeys(armored string) error {
	if strings.TrimSpace(armored) == "" {
		return nil
	}
	keys, err := openpgp.ReadArmoredKeyRing(strings.NewReader(armored))
	if err != nil || len(keys) == 0 {
		return errors.New("invalid signing keys: must be armored OpenPGP public keys")
	}
	for _, k := range keys {
		if k.PrivateKey != nil {
			return errors.New("invalid signing keys: must not contain a private key")
		}
		for _, sk := range k.Subkeys {
			if sk.PrivateKey != nil {
				return errors.New("invalid signing keys: must not contain a private key")
			}
		}
	}
	return nil
}
