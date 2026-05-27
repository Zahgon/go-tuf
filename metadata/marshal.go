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

package metadata

// The following marshal/unmarshal methods override the default behavior for for each TUF type
// in order to support unrecognized fields

func (signed RootType) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (signed *RootType) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (signed SnapshotType) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (signed *SnapshotType) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (signed TimestampType) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (signed *TimestampType) UnmarshalJSON(data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (signed TargetsType) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (signed *TargetsType) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

// populate the path field for each target

func (signed MetaFiles) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// length and hashes are optional

func (signed *MetaFiles) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (signed TargetFiles) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (signed *TargetFiles) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

// Per TUF spec, hashes are mandatory for target files

func (key Key) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (key *Key) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

// nolint

func (meta Metadata[T]) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (meta *Metadata[T]) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (s Signature) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *Signature) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (kv KeyVal) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (kv *KeyVal) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (role Role) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (role *Role) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (d Delegations) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// only one is allowed

func (d *Delegations) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (role DelegatedRole) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// make sure we have only one of the two (per spec)

func (role *DelegatedRole) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (role SuccinctRoles) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (role *SuccinctRoles) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

// Validate BitLength: must be between 1 and 32 inclusive.
// - BitLength determines the number of bins as 2^BitLength
// - We use the leftmost BitLength bits of a SHA-256 hash (32 bits max from 4 bytes)
// - BitLength < 1 would result in 0 or fractional bins
// - BitLength > 32 would cause a negative shift value in GetRolesForTarget

func (b *HexBytes) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (b HexBytes) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (b HexBytes) String() string { _ = "STUB: not implemented"; return "" }

// copyMapValues copies the values of the src map to dst
func copyMapValues(src, dst map[string]any) { _ = "STUB: not implemented"; return }
