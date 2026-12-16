package main

import (
	"os"
	"runtime"

	"github.com/stretchr/testify/require"
)

func (suite *ConfigCommandTestSuite) TestConfigMakesAnExistingFilePrivate() {
	if runtime.GOOS == "windows" {
		suite.T().Skip("file modes do not carry access rights on Windows")
	}
	require.NoError(suite.T(), os.WriteFile(defaultConfigFilePathFunc(), []byte("org: foo\n"), 0644))
	require.NoError(suite.T(), os.Chmod(defaultConfigFilePathFunc(), 0644))

	_, output, _, _, err := executeCommandC("config --set flow=bar")
	require.NoError(suite.T(), err, output)

	info, err := os.Stat(defaultConfigFilePathFunc())
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), os.FileMode(0600), info.Mode().Perm())
}

func (suite *ConfigCommandTestSuite) TestConfigEncryptsATokenGivenWithSet() {
	for _, key := range []string{"api-token", "API-TOKEN"} {
		suite.Run(key, func() {
			suite.SetupTest()

			_, output, _, _, err := executeCommandC("config --set " + key + "=top-secret")
			require.NoError(suite.T(), err, output)

			stored, err := os.ReadFile(defaultConfigFilePathFunc())
			require.NoError(suite.T(), err)
			require.NotContains(suite.T(), string(stored), "top-secret")
			require.Equal(suite.T(), "Bearer top-secret", suite.tokenSent())
		})
	}
}

func (suite *ConfigCommandTestSuite) TestConfigStoresNoTokenGivenWithSetWhenItCannotEncrypt() {
	suite.storeKey("not-a-key")

	_, output, _, _, err := executeCommandC("config --set api-token=top-secret")

	require.Error(suite.T(), err)
	require.Equal(suite.T(), "Error: failed to get AES encryption key: the stored encryption key cannot be read\n", output)
	stored, err := os.ReadFile(defaultConfigFilePathFunc())
	require.NoError(suite.T(), err)
	require.NotContains(suite.T(), string(stored), "top-secret")
}

func (suite *ConfigCommandTestSuite) TestConfigRefusesATokenGivenTwice() {
	_, output, _, _, err := executeCommandC("config --api-token one --set api-token=two")

	require.Error(suite.T(), err)
	require.Equal(suite.T(), "Error: the API token was given with both --api-token and --set api-token: use one of them\n", output)
}

func (suite *ConfigCommandTestSuite) TestConfigReplacesAStoredTokenGivenWithSet() {
	suite.configureToken("one")

	_, output, _, _, err := executeCommandC("config --set api-token=two")

	require.NoError(suite.T(), err, output)
	require.Equal(suite.T(), "Bearer two", suite.tokenSent())
}

func (suite *ConfigCommandTestSuite) TestConfigRefusesAnEmptyTokenGivenWithSet() {
	_, output, _, _, err := executeCommandC("config --set api-token=")

	require.Error(suite.T(), err)
	require.Equal(suite.T(), "Error: --set api-token was given an empty value: use --unset api-token to remove the token\n", output)
}

func (suite *ConfigCommandTestSuite) TestConfigHelpSaysHowValuesAreStored() {
	_, output, _, _, err := executeCommandC("config --help")
	require.NoError(suite.T(), err)
	require.Contains(suite.T(), output, "On Unix, the command sets the default config file mode to 0600")
	require.Contains(suite.T(), output, "stored as given")
}
