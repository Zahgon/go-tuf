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

var rootPath string

var initCmd = &cobra.Command{
	Use:     "init",
	Aliases: []string{"i"},
	Short:   "Initialize the client with trusted root.json metadata",
	Args:    cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		if RepositoryURL == "" {
			fmt.Println("Error: required flag(s) \"url\" not set")
			os.Exit(1)
		}
		return InitializeCmd()
	},
}

func init() {
	initCmd.Flags().StringVarP(&rootPath, "file", "f", "", "location of the trusted root metadata file")
	rootCmd.AddCommand(initCmd)
}

func InitializeCmd() error {
	_ = "STUB: not implemented"

	// set logger and debug verbosity level
	return nil
}

// prepare the local environment

// if there's no root.json file passed, try to download the 1.root.json from the repository URL

// no need to copy root.json to the metadata folder as we already download it in the expected location

// read the content of root.json

// verify the content

// Save the trusted root.json file to the metadata folder so it is available for future operations (if we haven't downloaded it)

// prepareEnvironment prepares the local environment
func prepareEnvironment() (string, error) {
	_ = "STUB: not implemented"
	// get working directory
	return "", nil
}

// create a folder for storing the artifacts

// create a destination folder for storing the downloaded target

// fetchTrustedRoot downloads the initial root metadata
func fetchTrustedRoot(metadataDir string) (string, error) {
	_ = "STUB: not implemented"
	// download the initial root metadata so we can bootstrap Trust-On-First-Use
	return "", nil
}

// write the downloaded root metadata to file
