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

package repository

import (
	"github.com/theupdateframework/go-tuf/v2/metadata"
)

// Type struct for storing metadata
type Type struct {
	root      *metadata.Metadata[metadata.RootType]
	snapshot  *metadata.Metadata[metadata.SnapshotType]
	timestamp *metadata.Metadata[metadata.TimestampType]
	targets   map[string]*metadata.Metadata[metadata.TargetsType]
}

// New creates an empty repository instance
func New() *Type { _ = "STUB: not implemented"; return nil }

// Root returns metadata of type Root
func (r *Type) Root() *metadata.Metadata[metadata.RootType] {
	_ = "STUB: not implemented"

	// SetRoot sets metadata of type Root
	return nil
}

func (r *Type) SetRoot(meta *metadata.Metadata[metadata.RootType]) {
	_ = "STUB: not implemented"

	// Snapshot returns metadata of type Snapshot
	return
}

func (r *Type) Snapshot() *metadata.Metadata[metadata.SnapshotType] {
	_ = "STUB: not implemented"

	// SetSnapshot sets metadata of type Snapshot
	return nil
}

func (r *Type) SetSnapshot(meta *metadata.Metadata[metadata.SnapshotType]) {
	_ = "STUB: not implemented"

	// Timestamp returns metadata of type Timestamp
	return
}

func (r *Type) Timestamp() *metadata.Metadata[metadata.TimestampType] {
	_ = "STUB: not implemented"
	return nil

	// SetTimestamp sets metadata of type Timestamp
}

func (r *Type) SetTimestamp(meta *metadata.Metadata[metadata.TimestampType]) {
	_ = "STUB: not implemented"
	return

	// Targets returns metadata of type Targets
}

func (r *Type) Targets(name string) *metadata.Metadata[metadata.TargetsType] {
	_ = "STUB: not implemented"
	return nil

	// SetTargets sets metadata of type Targets
}

func (r *Type) SetTargets(name string, meta *metadata.Metadata[metadata.TargetsType]) {
	_ = "STUB: not implemented"
	return
}
