package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type configOptions struct {
	setKeys   map[string]string
	unSetKeys []string
}

const configShortDesc = `Config global Kosli flags values and store them in $HOME/.kosli.yml .  `

const configLongDesc = configShortDesc + `

Flag values are determined in the following order (highest precedence first):
- command line flags on each executed command.
- environment variables.
- custom config file provided with the --config-file flag or the KOSLI_CONFIG_FILE env var.
- default config file in $HOME/.kosli.yml

A config file in the directory a command runs from is never read unless it is named
with --config-file or KOSLI_CONFIG_FILE.

You can configure global Kosli flags (the ones that apply to all/most commands) using their dedicated
convenience flags (e.g. --org). 

The API token is stored encrypted in the config file, whether it is given with --api-token or with
--set API-TOKEN=value. Its encryption key is kept in the credentials manager on your machine.

Other Kosli flags can be configured using the --set flag which takes a comma-separated list of key=value pairs.
Keys correspond to the specific flag name, capitalized. For instance: --flow would be set using --set FLOW=value
Any other value given with --set is stored as given, in plain text.

On Unix, the command sets the default config file mode to 0600 each time it writes the file.
`

const configExample = `
# configure global flags in your default config file
kosli config --org=yourOrg \
	--api-token=yourAPIToken \
	--host=https://app.kosli.com \
	--debug=false \
	--max-api-retries=3 \
	--http-proxy=http://192.0.0.1:8080

# configure non-global flags in your default config file
kosli config --set FLOW=yourFlowName

# remove a key from the default config file
kosli config --unset FLOW
`

func newConfigCmd(out io.Writer) *cobra.Command {
	o := new(configOptions)
	cmd := &cobra.Command{
		Use:     "config",
		Short:   configShortDesc,
		Long:    configLongDesc,
		Example: configExample,
		Args:    cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("config-file") {
				return fmt.Errorf("cannot use --config-file with config command")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run()
		},
	}

	cmd.Flags().StringToStringVar(&o.setKeys, "set", map[string]string{}, setTagsFlag)
	cmd.Flags().StringSliceVar(&o.unSetKeys, "unset", []string{}, unsetTagsFlag)

	return cmd
}

// checkSetAPIToken refuses a --set api-token that is empty, or that comes with
// a typed --api-token.
func (o *configOptions) checkSetAPIToken() error {
	for key, value := range o.setKeys {
		if !strings.EqualFold(key, "api-token") {
			continue
		}
		if value == "" {
			return errors.New("--set api-token was given an empty value: use --unset api-token to remove the token")
		}
		if global.ApiToken != "" && !flagCameFromConfig("api-token") {
			return errors.New("the API token was given with both --api-token and --set api-token: use one of them")
		}
	}
	return nil
}

func (o *configOptions) run() error {
	if err := o.checkSetAPIToken(); err != nil {
		return err
	}
	path := defaultConfigFilePathFunc()
	// An empty path means no home directory could be resolved. Continuing would
	// write the config into the current working directory, which is never where
	// the default config file belongs.
	if path == "" {
		return errors.New("setting default config failed. Could not determine your home directory. Set HOME, or pass --config-file to the commands you run")
	}
	if err := readPrivateConfig(path); err != nil {
		return err
	}
	if err := applyGlobalConfig(); err != nil {
		return err
	}
	if err := o.applyOverrides(); err != nil {
		return err
	}

	if err := viper.WriteConfig(); err != nil {
		return fmt.Errorf("setting default config failed. Error writing config file: %s", err)
	}

	logger.Info("default config file [%s] updated successfully.", path)
	return nil
}

func applyGlobalConfig() error {
	if global.Org != "" {
		viper.Set("org", global.Org)
	}
	if global.Host != defaultHost {
		viper.Set("host", global.Host)
	}
	if global.MaxAPIRetries != defaultMaxAPIRetries {
		viper.Set("max-api-retries", global.MaxAPIRetries)
	}
	if global.HttpProxy != "" {
		viper.Set("http-proxy", global.HttpProxy)
	}

	viper.Set("debug", global.Debug)
	viper.Set("dry-run", global.DryRun)

	if global.ApiToken != "" {
		encrypted, err := encryptedAPIToken(global.ApiToken)
		if err != nil {
			return err
		}
		viper.Set("api-token", encrypted)
	}

	return nil
}

func (o *configOptions) applyOverrides() error {
	for key, value := range o.setKeys {
		if strings.EqualFold(key, "api-token") {
			encrypted, err := encryptedAPIToken(value)
			if err != nil {
				return err
			}
			value = encrypted
		}
		viper.Set(key, value)
	}

	for _, key := range o.unSetKeys {
		viper.Set(key, nil)
	}

	return nil
}
