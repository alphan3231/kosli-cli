package main

import (
	"encoding/binary"
	"net/http"
	"strings"
	"unicode/utf16"

	"github.com/kosli-dev/cli/internal/security"
	"github.com/stretchr/testify/require"
)

// rawEncryptionKey is a key as the CLI stored it before it stored text: bytes
// that are not valid UTF-8 and are valid UTF-16LE.
var rawEncryptionKey = strings.Repeat("\x80\x81\xe9\x00", 8)

// readAsUTF16 is what go-keyring 0.2.9 returns on Windows for a credential
// it takes for UTF-16LE text.
func readAsUTF16(blob string) string {
	units := make([]uint16, len(blob)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16([]byte(blob[2*i:]))
	}
	return string(utf16.Decode(units))
}

func (suite *ConfigCommandTestSuite) storedKey() string {
	key, err := security.GetSecretFromCredentialsStore(credentialsStoreKeySecretName)
	require.NoError(suite.T(), err)
	return key
}

func (suite *ConfigCommandTestSuite) storeKey(key string) {
	require.NoError(suite.T(), security.SetSecretInCredentialsStore(credentialsStoreKeySecretName, key))
}

func (suite *ConfigCommandTestSuite) configureToken(token string) {
	_, output, _, _, err := executeCommandC("config --api-token " + token)
	require.NoError(suite.T(), err, output)
}

// tokenSent is the Authorization header a command sends when its API token
// comes from the config file.
func (suite *ConfigCommandTestSuite) tokenSent() string {
	host := newFakeKosliHost(suite.T(), http.StatusOK)
	_, _, _, _, _ = executeCommandC("list environments --org foo --max-api-retries 0 --host " + host.url)
	require.Len(suite.T(), host.tokens, 1)
	return host.tokens[0]
}

func (suite *ConfigCommandTestSuite) TestConfigStoresNewEncryptionKeyAsText() {

	suite.configureToken("top-secret")

	require.True(suite.T(), strings.HasPrefix(suite.storedKey(), "kosli-aes256:"))
	require.Equal(suite.T(), "Bearer top-secret", suite.tokenSent())
}

func (suite *ConfigCommandTestSuite) TestConfigKeepsRawEncryptionKey() {
	suite.storeKey(rawEncryptionKey)

	suite.configureToken("top-secret")

	require.Equal(suite.T(), rawEncryptionKey, suite.storedKey())
	require.Equal(suite.T(), "Bearer top-secret", suite.tokenSent())
}

func (suite *ConfigCommandTestSuite) TestRawEncryptionKeyReadAsUTF16() {
	suite.storeKey(rawEncryptionKey)
	suite.configureToken("top-secret")
	suite.storeKey(readAsUTF16(rawEncryptionKey))

	require.Equal(suite.T(), "Bearer top-secret", suite.tokenSent())

	suite.configureToken("new-secret")
	require.Equal(suite.T(), "Bearer new-secret", suite.tokenSent())
}

func (suite *ConfigCommandTestSuite) TestConfigFailsOnUnreadableEncryptionKey() {
	suite.storeKey("not-a-key")

	_, output, _, _, err := executeCommandC("config --api-token top-secret")

	require.Error(suite.T(), err)
	require.Equal(suite.T(), "Error: failed to get AES encryption key: the stored encryption key cannot be read\n", output)
}
