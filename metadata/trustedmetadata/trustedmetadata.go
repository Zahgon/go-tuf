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

package trustedmetadata

import (
	"time"

	"github.com/theupdateframework/go-tuf/v2/metadata"
)

// TrustedMetadata struct for storing trusted metadata.
//
// Thread Safety: TrustedMetadata is NOT safe for concurrent use. If multiple
// goroutines need to access a TrustedMetadata instance concurrently, external
// synchronization is required (e.g., a sync.Mutex).
type TrustedMetadata struct {
	Root      *metadata.Metadata[metadata.RootType]
	Snapshot  *metadata.Metadata[metadata.SnapshotType]
	Timestamp *metadata.Metadata[metadata.TimestampType]
	Targets   map[string]*metadata.Metadata[metadata.TargetsType]
	RefTime   time.Time
}

// New creates a new TrustedMetadata instance which ensures that the
// collection of metadata in it is valid and trusted through the whole
// client update workflow. It provides easy ways to update the metadata
// with the caller making decisions on what is updated
func New(rootData []byte) (*TrustedMetadata, error) { _ = "STUB: not implemented"; return nil, nil }

// load and validate the local root metadata
// valid initial trusted root metadata is required

// UpdateRoot verifies and loads “rootData“ as new root metadata.
// Note that an expired intermediate root is considered valid: expiry is
// only checked for the final root in UpdateTimestamp()
func (trusted *TrustedMetadata) UpdateRoot(rootData []byte) (*metadata.Metadata[metadata.RootType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// generate root metadata

// check metadata type matches root

// verify that new root is signed by trusted root

// verify version

// verify that new root is signed by itself

// save root if verified

// UpdateTimestamp verifies and loads “timestampData“ as new timestamp metadata.
// Note that an intermediate timestamp is allowed to be expired. "TrustedMetadata"
// will error in this case but the intermediate timestamp will be loaded.
// This way a newer timestamp can still be loaded (and the intermediate
// timestamp will be used for rollback protection). Expired timestamp will
// prevent loading snapshot metadata.
func (trusted *TrustedMetadata) UpdateTimestamp(timestampData []byte) (*metadata.Metadata[metadata.TimestampType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// client workflow 5.3.10: Make sure final root is not expired.

// no need to check for 5.3.11 (fast forward attack recovery):
// timestamp/snapshot can not yet be loaded at this point

// check metadata type matches timestamp

// verify that new timestamp is signed by trusted root

// if an existing trusted timestamp is updated,
// check for a rollback attack

// prevent rolling back timestamp version

// keep using old timestamp if versions are equal

// prevent rolling back snapshot version

// expiry not checked to allow old timestamp to be used for rollback
// protection of new timestamp: expiry is checked in UpdateSnapshot()
// save root if verified

// timestamp is loaded: error if it is not valid _final_ timestamp

// all okay

// checkFinalTimestamp verifies if trusted timestamp is not expired
func (trusted *TrustedMetadata) checkFinalTimestamp() error { _ = "STUB: not implemented"; return nil }

// UpdateSnapshot verifies and loads “snapshotData“ as new snapshot metadata.
// Note that an intermediate snapshot is allowed to be expired and version
// is allowed to not match timestamp meta version: TrustedMetadata
// will error for case of expired metadata or when using bad versions but the
// intermediate snapshot will be loaded. This way a newer snapshot can still
// be loaded (and the intermediate snapshot will be used for rollback protection).
// Expired snapshot or snapshot that does not match timestamp meta version will
// prevent loading targets.
func (trusted *TrustedMetadata) UpdateSnapshot(snapshotData []byte, isTrusted bool) (*metadata.Metadata[metadata.SnapshotType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// snapshot cannot be loaded if final timestamp is expired

// verify non-trusted data against the hashes in timestamp, if any.
// trusted snapshot data has already been verified once.

// check metadata type matches snapshot

// verify that new snapshot is signed by trusted root

// version not checked against meta version to allow old snapshot to be
// used in rollback protection: it is checked when targets is updated

// if an existing trusted snapshot is updated, check for rollback attack

// prevent removal of any metadata in meta

// prevent rollback of any metadata versions

// expiry not checked to allow old snapshot to be used for rollback
// protection of new snapshot: it is checked when targets is updated

// snapshot is loaded, but we error if it's not valid _final_ snapshot

// all okay

// checkFinalSnapshot verifies if it's not expired and snapshot version matches timestamp meta version
func (trusted *TrustedMetadata) checkFinalSnapshot() error { _ = "STUB: not implemented"; return nil }

// UpdateTargets verifies and loads “targetsData“ as new top-level targets metadata.
func (trusted *TrustedMetadata) UpdateTargets(targetsData []byte) (*metadata.Metadata[metadata.TargetsType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// UpdateDelegatedTargets verifies and loads “targetsData“ as new metadata for target “roleName“
func (trusted *TrustedMetadata) UpdateDelegatedTargets(targetsData []byte, roleName, delegatorName string) (*metadata.Metadata[metadata.TargetsType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// targets cannot be loaded if final snapshot is expired or its version
// does not match meta version in timestamp

// check if delegator metadata is present

// Verify against the hashes in snapshot, if any

// check metadata type matches targets

// get delegator metadata and verify the new delegatee

// check versions

// check expiration

// loadTrustedRoot verifies and loads "data" as trusted root metadata.
// Note that an expired initial root is considered valid: expiry is
// only checked for the final root in “UpdateTimestamp()“.
func (trusted *TrustedMetadata) loadTrustedRoot(rootData []byte) error {
	_ = "STUB: not implemented"
	return nil

	// generate root metadata
}

// check metadata type matches root

// verify root by itself

// save root if verified
