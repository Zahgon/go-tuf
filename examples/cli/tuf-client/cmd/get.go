// Copyright 2024 The Update Framework Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License
//
// SPDX-License-Identifier: Apache-2.0
//

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var targetsURL string
var useNonHashPrefixedTargetFiles bool

type localConfig struct {
	MetadataDir string
	DownloadDir string
	MetadataURL string
	TargetsURL  string
}

var getCmd = &cobra.Command{
	Use:     "get",
	Aliases: []string{"g"},
	Short:   "Download a target file",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if RepositoryURL == "" {
			fmt.Println("Error: required flag(s) \"url\" not set")
			os.Exit(1)
		}
		return GetCmd(args[0])
	},
}

func init() {
	getCmd.Flags().StringVarP(&targetsURL, "turl", "t", "", "URL of where the target files are hosted")
	getCmd.Flags().BoolVarP(&useNonHashPrefixedTargetFiles, "nonprefixed", "", false, "Do not use hash-prefixed target files with consistent snapshots")
	rootCmd.AddCommand(getCmd)
}

func GetCmd(target string) error {
	_ = "STUB: not implemented"
	// set logger and debug verbosity level
	return nil
}

// verify the client environment was initialized and fetch path names

// read the trusted root metadata

// updater configuration
// default config

// create an Updater instance

// try to build the top-level metadata

// search if the desired target is available

// target is available, so let's see if the target is already present locally

// target is not present locally, so let's try to download it

func verifyEnv() (*localConfig, error) {
	_ = "STUB: not implemented"
	// get working directory
	return nil, nil
}

// if no targetsURL is set, we expect that the target files are located at the same location where the metadata is

// start populating what we need

// verify there's local metadata folder

// verify there's local download folder

// verify there's a local root.json available for bootstrapping trust
