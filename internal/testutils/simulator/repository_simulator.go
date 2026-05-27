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

package simulator

// Test utility to simulate a repository

// RepositorySimulator provides methods to modify repository metadata so that it's
// easy to "publish" new repository versions with modified metadata, while serving
// the versions to client test code.

// RepositorySimulator implements FetcherInterface so Updaters in tests can use it
// as a way to "download" new metadata from remote: in practice no downloading,
// network connections or even file access happens as RepositorySimulator serves
// everything from memory.

// Metadata and targets "hosted" by the simulator are made available in URL paths
// "/metadata/..." and "/targets/..." respectively.

// Example::

//     // Initialize repository with top-level metadata
//     sim := simulator.NewRepository()

//     // metadata can be modified directly: it is immediately available to clients
//     sim.Snapshot.Version += 1

//     // As an exception, new root versions require explicit publishing
//     sim.Root.Version += 1
//     sim.PublishRoot()

//     // there are helper functions
//     sim.AddTarget("targets", b"content", "targetpath")
//     sim.Targets.Version += 1
//     sim.UpdateSnapshot()
// """

import (
	"crypto/ed25519"
	"time"

	"github.com/sigstore/sigstore/pkg/signature"
	"github.com/theupdateframework/go-tuf/v2/metadata"
	"github.com/theupdateframework/go-tuf/v2/metadata/fetcher"
)

var SPEC_VER = "." + metadata.SPECIFICATION_VERSION

type FTMetadata struct {
	Name  string
	Value int
}

type FTTargets struct {
	Name  string
	Value *string
}

// FetchTracker contains actual target data
// and the related target metadata
type FetchTracker struct {
	Metadata []FTMetadata
	Targets  []FTTargets
}

// RepositoryTarget contains actual target data
// and the related target metadata
type RepositoryTarget struct {
	Data       []byte
	TargetFile *metadata.TargetFiles
}

// RepositorySimulator simulates a repository that can be used for testing
type RepositorySimulator struct {
	fetcher.Fetcher
	MDDelegates                    map[string]metadata.Metadata[metadata.TargetsType]
	SignedRoots                    [][]byte
	Signers                        map[string]map[string]*signature.Signer
	TargetFiles                    map[string]RepositoryTarget
	ComputeMetafileHashesAndLength bool
	PrefixTargetsWithHash          bool
	DumpDir                        string
	DumpVersion                    int64
	FetchTracker                   FetchTracker
	SafeExpiry                     time.Time
	MDTargets                      *metadata.Metadata[metadata.TargetsType]
	MDSnapshot                     *metadata.Metadata[metadata.SnapshotType]
	MDTimestamp                    *metadata.Metadata[metadata.TimestampType]
	MDRoot                         *metadata.Metadata[metadata.RootType]
	LocalDir                       string
}

// New initializes a RepositorySimulator
func NewRepository() *RepositorySimulator { _ = "STUB: not implemented"; return nil }

// Other metadata is signed on-demand (when fetched) but roots must be
// explicitly published with PublishRoot() which maintains this list

// Signers are used on-demand at fetch time to sign metadata
// keys are roles, values are map of {keyid: signer}

// Target downloads are served from this map

// Whether to compute hashes and length for meta in snapshot/timestamp

// Enable hash-prefixed target file names

func (rs *RepositorySimulator) setupMinimalValidRepository() { _ = "STUB: not implemented"; return }

func (rs *RepositorySimulator) Root() metadata.RootType {
	_ = "STUB: not implemented"
	return *new(metadata.RootType)
}

func (rs *RepositorySimulator) Timestamp() metadata.TimestampType {
	_ = "STUB: not implemented"
	return *new(metadata.TimestampType)
}

func (rs *RepositorySimulator) Snapshot() metadata.SnapshotType {
	_ = "STUB: not implemented"
	return *new(metadata.SnapshotType)
}

func (rs *RepositorySimulator) Targets() metadata.TargetsType {
	_ = "STUB: not implemented"
	return *new(metadata.TargetsType)
}

// AllTargets allows receiving role name and signed portion of targets one by one
func (rs *RepositorySimulator) AllTargets() <-chan metadata.TargetsType {
	_ = "STUB: not implemented"
	return nil
}

func CreateKey() (*ed25519.PublicKey, *ed25519.PrivateKey, *signature.Signer) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (rs *RepositorySimulator) AddSigner(role string, keyID string, signer signature.Signer) {
	_ = "STUB: not implemented"
	return
}

// RotateKeys removes all keys for role, then add threshold of new keys
func (rs *RepositorySimulator) RotateKeys(role string) { _ = "STUB: not implemented"; return }

// PublishRoot signs and stores a new serialized version of root
func (rs *RepositorySimulator) PublishRoot() { _ = "STUB: not implemented"; return }

func lastIndex(str string, delimiter string) (string, string, string) {
	_ = "STUB: not implemented"
	// TODO: check if contained and lengths
	return "", "", ""
}

func partition(s string, delimiter string) (string, string) {
	_ = "STUB: not implemented"
	return "", ""
}

func (rs *RepositorySimulator) DownloadFile(urlPath string, maxLength int64, _ time.Duration) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func IsWindowsPath(path string) bool { _ = "STUB: not implemented"; return false }

func trimPrefix(path string, prefix string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func hasPrefix(path, prefix string) bool { _ = "STUB: not implemented"; return false }

func hasSuffix(path, prefix string) bool { _ = "STUB: not implemented"; return false }

func (rs *RepositorySimulator) fetch(urlPath string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FetchTarget returns data for 'targetPath', checking 'targetHash' if it is given.
// If hash is None, then consistentSnapshot is not used
func (rs *RepositorySimulator) FetchTarget(targetPath string, targetHash string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func contains(hashes map[string]metadata.HexBytes, targetHash []byte) bool {
	_ = "STUB: not implemented"
	return false
}

// FetchMetadata returns signed metadata for 'role', using 'version' if it is given.
// If version is None, non-versioned metadata is being requested
func (rs *RepositorySimulator) FetchMetadata(role string, version *int) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Decode role for the metadata
// role, _ = strconv.Unquote(role)

// Return a version previously serialized in PublishRoot()

// Sign and serialize the requested metadata

func signMetadata[T metadata.Roles](role string, md *metadata.Metadata[T], rs *RepositorySimulator) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// TODO: check if a bool argument should be added to Sign as in python-tuf
// Not appending only for a local repo example !!! missing type for signers

// TODO: test if the version is the correct one
// log.Printf("fetched %s v%d with %d sigs", role, md.GetVersion(), len(rs.Signers[role]))

func (rs *RepositorySimulator) computeHashesAndLength(role string) (map[string]metadata.HexBytes, int) {
	_ = "STUB: not implemented"
	return nil, 0
}

// UpdateTimestamp updates timestamp and assign snapshot version
// to snapshot meta version
func (rs *RepositorySimulator) UpdateTimestamp() { _ = "STUB: not implemented"; return }

// UpdateSnapshot updates snapshot, assigns targets versions
// and updates timestamp
func (rs *RepositorySimulator) UpdateSnapshot() { _ = "STUB: not implemented"; return }

// Given a delegator name return, its corresponding TargetsType object
func (rs *RepositorySimulator) getDelegator(delegatorName string) *metadata.TargetsType {
	_ = "STUB: not implemented"
	return nil
}

// AddTarget creates a target from data and adds it to the TargetFiles.
func (rs *RepositorySimulator) AddTarget(role string, data []byte, path string) {
	_ = "STUB: not implemented"
	return
}

// AddDelegation adds delegated target role to the repository
func (rs *RepositorySimulator) AddDelegation(delegatorName string, role metadata.DelegatedRole, targets metadata.TargetsType) {
	_ = "STUB: not implemented"
	return
}

// Create delegation

// Put delegation last by default

// By default add one new key for the role

// AddSuccinctRoles adds succinct roles info to a delegator with name "delegatorName".
//
// Note that for each delegated role represented by succinct roles an empty
// Targets instance is created
func (rs *RepositorySimulator) AddSuccinctRoles(delegatorName string, bitLength int, namePrefix string) {
	_ = "STUB: not implemented"
	return
}

// Add targets metadata for all bins

// Write dumps current repository metadata to rs.DumpDir

// This is a debugging tool: dumping repository state before running
// Updater refresh may be useful while debugging a test.
func (rs *RepositorySimulator) Write() { _ = "STUB: not implemented"; return }
