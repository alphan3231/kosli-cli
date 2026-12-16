package main

import (
	"fmt"

	"github.com/kosli-dev/cli/internal/security"
	keyring "github.com/zalando/go-keyring"
)

// encryptedAPIToken returns the token as the config file stores it.
func encryptedAPIToken(token string) (string, error) {
	key, err := apiTokenEncryptionKey()
	if err != nil {
		return "", err
	}
	encrypted, err := security.AESEncrypt(token, key)
	if err != nil {
		return "", err
	}
	return string(encrypted), nil
}

// apiTokenEncryptionKey returns the key that encrypts the API token in the
// config file, making and storing one when the credentials store has none.
func apiTokenEncryptionKey() ([]byte, error) {
	stored, err := security.GetSecretFromCredentialsStore(credentialsStoreKeySecretName)
	if err == keyring.ErrNotFound {
		key, err := security.GenerateRandomAESKey()
		if err != nil {
			return nil, fmt.Errorf("failed to generate a new AES encryption key: %s", err)
		}
		err = security.SetSecretInCredentialsStore(credentialsStoreKeySecretName, security.EncodeAESKey(key))
		if err != nil {
			return nil, fmt.Errorf("failed to save AES encryption key in credentials store: %s", err)
		}
		return key, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get AES encryption key: %s", err)
	}
	key, err := security.DecodeAESKey(stored)
	if err != nil {
		return nil, fmt.Errorf("failed to get AES encryption key: %s", err)
	}
	return key, nil
}
