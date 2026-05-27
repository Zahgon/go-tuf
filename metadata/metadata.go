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

import (
	"time"

	"github.com/sigstore/sigstore/pkg/signature"
)

// Root return new metadata instance of type Root
func Root(expires ...time.Time) *Metadata[RootType] {
	_ = "STUB: not implemented"
	// expire now if there's nothing set
	return nil
}

// populate Roles

// Snapshot return new metadata instance of type Snapshot
func Snapshot(expires ...time.Time) *Metadata[SnapshotType] {
	_ = "STUB: not implemented"
	// expire now if there's nothing set
	return nil
}

// Timestamp return new metadata instance of type Timestamp
func Timestamp(expires ...time.Time) *Metadata[TimestampType] {
	_ = "STUB: not implemented"
	// expire now if there's nothing set
	return nil
}

// Targets return new metadata instance of type Targets
func Targets(expires ...time.Time) *Metadata[TargetsType] {
	_ = "STUB: not implemented"
	// expire now if there's nothing set
	return nil
}

// TargetFile return new metadata instance of type TargetFiles
func TargetFile() *TargetFiles { _ = "STUB: not implemented"; return nil }

// MetaFile return new metadata instance of type MetaFile
func MetaFile(version int64) *MetaFiles {
	_ = "STUB: not implemented"

	// attempting to set incorrect version
	return nil
}

// FromFile load metadata from file
func (meta *Metadata[T]) FromFile(name string) (*Metadata[T], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FromBytes deserialize metadata from bytes
func (meta *Metadata[T]) FromBytes(data []byte) (*Metadata[T], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ToBytes serialize metadata to bytes
func (meta *Metadata[T]) ToBytes(pretty bool) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ToFile save metadata to file
func (meta *Metadata[T]) ToFile(name string, pretty bool) error {
	_ = "STUB: not implemented"
	return nil
}

// Sign create signature over Signed and assign it to Signatures
func (meta *Metadata[T]) Sign(signer signature.Signer) (*Signature, error) {
	_ = "STUB: not implemented"
	// encode the Signed part to canonical JSON so signatures are consistent
	return nil, nil
}

// sign the Signed part

// get the signer's PublicKey

// convert to TUF Key type to get keyID

// build signature

// update the Signatures part

// return the new signature

// VerifyDelegate verifies that delegatedMetadata is signed with the required
// threshold of keys for the delegated role delegatedRole
func (meta *Metadata[T]) VerifyDelegate(delegatedRole string, delegatedMetadata any) error {
	_ = "STUB: not implemented"

	// keyed by SHA-256 of the PKIX-marshaled public key bytes, not by keyID,
	// so two *Key records that resolve to the same underlying public key
	// (e.g. registered under both "ecdsa" and "ecdsa-sha2-nistp256") count
	// as a single threshold contribution.
	return nil
}

// collect keys, keyIDs and threshold based on delegator type

// Root delegator

// the delegated role was not found, no need to proceed

// Targets delegator

// the delegated role was not found, no need to proceed

// if there are no keyIDs for that role it means there's no delegation found

// loop through each role keyID

// convert to a PublicKey type

// use corresponding hash function for key type

// load a verifier based on that key
// handle RSA PSS scheme separately as the LoadVerifier function doesn't identify it correctly
// Note we should support RSA PSS, not RSA PKCS1v15 (which is what LoadVerifier would return)
// Reference: https://theupdateframework.github.io/specification/latest/#file-formats-keys

// Load a verifier for rsa

// Load a verifier for ed25519 and ecdsa

// collect the signature for that key and build the payload we'll verify
// based on the Signed part of the delegated metadata

// verify if the signature for that payload corresponds to the given key

// failed to verify the metadata with that key ID

// save the verified public-key fingerprint only if verification passed

// check if the amount of valid signatures is enough

// IsExpired returns true if metadata is expired.
// It checks if referenceTime is after Signed.Expires
func (signed *RootType) IsExpired(referenceTime time.Time) bool {
	_ = "STUB: not implemented"
	return false
}

// IsExpired returns true if metadata is expired.
// It checks if referenceTime is after Signed.Expires
func (signed *SnapshotType) IsExpired(referenceTime time.Time) bool {
	_ = "STUB: not implemented"
	return false
}

// IsExpired returns true if metadata is expired.
// It checks if referenceTime is after Signed.Expires
func (signed *TimestampType) IsExpired(referenceTime time.Time) bool {
	_ = "STUB: not implemented"
	return false
}

// IsExpired returns true if metadata is expired.
// It checks if referenceTime is after Signed.Expires
func (signed *TargetsType) IsExpired(referenceTime time.Time) bool {
	_ = "STUB: not implemented"
	return false
}

// VerifyLengthHashes checks whether the MetaFiles data matches its corresponding
// length and hashes
func (f *MetaFiles) VerifyLengthHashes(data []byte) error {
	_ = "STUB: not implemented"
	// hashes and length are optional for MetaFiles
	return nil
}

// VerifyLengthHashes checks whether the TargetFiles data matches its corresponding
// length and hashes
func (f *TargetFiles) VerifyLengthHashes(data []byte) error {
	_ = "STUB: not implemented"
	// Per TUF spec, hashes are mandatory for target files
	return nil
}

// Equal checks whether the source target file matches another
func (source *TargetFiles) Equal(expected TargetFiles) bool {
	_ = "STUB: not implemented"
	return false
}

// FromFile generate TargetFiles from file
func (t *TargetFiles) FromFile(localPath string, hashes ...string) (*TargetFiles, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// read file

// FromBytes generate TargetFiles from bytes
func (t *TargetFiles) FromBytes(localPath string, data []byte, hashes ...string) (*TargetFiles, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// use default hash algorithm if not set

// calculate length

// ClearSignatures clears Signatures
func (meta *Metadata[T]) ClearSignatures() { _ = "STUB: not implemented"; return }

// IsDelegatedPath determines whether the given "targetFilepath" is in one of
// the paths that "DelegatedRole" is trusted to provide
func (role *DelegatedRole) IsDelegatedPath(targetFilepath string) (bool, error) {
	_ = "STUB: not implemented"
	return false,

		// standard delegations
		nil
}

//  A delegated role path may be an explicit path or glob
//  pattern (Unix shell-style wildcards).

// hash bin delegations - calculate the hash of the filepath to determine in which bin to find the target.

// Determine whether “targetpath“ matches the “pathpattern“.
func isTargetInPathPattern(targetpath string, pathpattern string) bool {
	_ = "STUB: not implemented"
	// We need to make sure that targetpath and pathpattern are pointing to
	// the same directory as fnmatch doesn't threat "/" as a special symbol.
	return false
}

// Every part in the pathpattern could include a glob pattern, that's why
// each of the target and pathpattern parts should match.

// GetRolesForTarget return the names and terminating status of all
// delegated roles who are responsible for targetFilepath
// Note the result should be an ordered list, ref. https://github.com/theupdateframework/go-tuf/security/advisories/GHSA-4f8r-qqr9-fq8j
func (role *Delegations) GetRolesForTarget(targetFilepath string) []RoleResult {
	_ = "STUB: not implemented"
	return nil

	// Standard delegations
}

// SuccinctRoles delegations

// We preserve the same order as the actual roles list

// GetRolesForTarget calculate the name of the delegated role responsible for "targetFilepath".
// The target at path "targetFilepath" is assigned to a bin by casting
// the left-most "BitLength" of bits of the file path hash digest to
// int, using it as bin index between 0 and “2**BitLength-1”.
func (role *SuccinctRoles) GetRolesForTarget(targetFilepath string) []RoleResult {
	_ = "STUB: not implemented"
	// calculate the suffixLen value based on the total number of bins in
	// hex. If bit_length = 10 then numberOfBins = 1024 or bin names will
	// have a suffix between "000" and "3ff" in hex and suffixLen will be 3
	// meaning the third bin will have a suffix of "003"
	return nil
}

// suffixLen is calculated based on "numberOfBins - 1" as the name
// of the last bin contains the number "numberOfBins -1" as a suffix.

// we can't ever need more than 4 bytes (32 bits)

// right shift hash bytes, so that we only have the leftmost
// bit_length bits that we care about

// add zero padding if necessary and cast to hex the suffix

// we consider all succinct_roles as terminating.
// for more information, read TAP 15.

// GetRoles returns the names of all different delegated roles
func (role *SuccinctRoles) GetRoles() []string { _ = "STUB: not implemented"; return nil }

func (role *SuccinctRoles) GetSuffixLen() (int, int) { _ = "STUB: not implemented"; return 0, 0 }

// IsDelegatedRole returns whether the given roleName is in one of
// the delegated roles that “SuccinctRoles“ represents
func (role *SuccinctRoles) IsDelegatedRole(roleName string) bool {
	_ = "STUB: not implemented"
	return false
}

// check if the roleName prefix is what we would expect

// check if the roleName suffix length is what we would expect

// make sure suffix is hex value and get bin number

// check if the bin we calculated is indeed within the range of what we support

// AddKey adds new signing key for delegated role "role"
// keyID: Identifier of the key to be added for "role".
// key: Signing key to be added for "role".
// role: Name of the role, for which "key" is added.
func (signed *RootType) AddKey(key *Key, role string) error {
	_ = "STUB: not implemented"
	// verify role is present
	return nil
}

// add keyID to role

// update Keys
// TODO: should we check if we don't accidentally override an existing keyID with another key value?

// RevokeKey revoke key from “role“ and updates the Keys store.
// keyID: Identifier of the key to be removed for “role“.
// role: Name of the role, for which a signing key is removed.
func (signed *RootType) RevokeKey(keyID, role string) error {
	_ = "STUB: not implemented"
	// verify role is present
	return nil
}

// verify keyID is present for given role

// remove keyID from role

// overwrite the old keyID slice

// check if keyID is used by other roles too

// delete the keyID from Keys if it's not used anywhere else

// AddKey adds new signing key for delegated role "role"
// key: Signing key to be added for "role".
// role: Name of the role, for which "key" is added.
// If SuccinctRoles is used then the "role" argument can be ignored.
func (signed *TargetsType) AddKey(key *Key, role string) error {
	_ = "STUB: not implemented"
	// check if Delegations are even present
	return nil
}

// standard delegated roles

// loop through all delegated roles

// if role is found

// add key if keyID is not already part of keyIDs for that role

// TODO: should we check if we don't accidentally override an existing keyID with another key value?

// add key if keyID is not already part of keyIDs for the SuccinctRoles role

// TODO: should we check if we don't accidentally override an existing keyID with another key value?

// TODO: should we check if we don't accidentally override an existing keyID with another key value?

// RevokeKey revokes key from delegated role "role" and updates the delegations key store
// keyID: Identifier of the key to be removed for “role“.
// role: Name of the role, for which a signing key is removed.
func (signed *TargetsType) RevokeKey(keyID string, role string) error {
	_ = "STUB: not implemented"
	// check if Delegations are even present
	return nil
}

// standard delegated roles

// loop through all delegated roles

// if role is found

// check if keyID is present in keyIDs for that role

// remove keyID from role

// overwrite the old keyID slice for that role

// check if keyID is used by other roles too

// delete the keyID from Keys if it's not used anywhere else

// we haven't found the delegated role

// check if keyID is used by SuccinctRoles role

// remove keyID from the SuccinctRoles role

// overwrite the old keyID slice for SuccinctRoles role

// delete the keyID from Keys since it can not be used anywhere else

// Equal checks whether one hash set equals another
func (source Hashes) Equal(expected Hashes) bool { _ = "STUB: not implemented"; return false }

// hash type match found

// hash values don't match

// verifyLength verifies if the passed data has the corresponding length
func verifyLength(data []byte, length int64) error { _ = "STUB: not implemented"; return nil }

// verifyHashes verifies if the hash of the passed data corresponds to it
func verifyHashes(data []byte, hashes Hashes) error { _ = "STUB: not implemented"; return nil }

// fromBytes return a *Metadata[T] object from bytes and verifies
// that the data corresponds to the caller struct type
func fromBytes[T Roles](data []byte) (*Metadata[T], error) {
	_ = "STUB: not implemented"
	return nil,

		// verify that the type we used to create the object is the same as the type of the metadata file
		nil
}

// if all is okay, unmarshal meta to the desired Metadata[T] type

// Make sure signature key IDs are unique

// checkUniqueSignatures verifies if the signature key IDs are unique for that metadata
func checkUniqueSignatures[T Roles](meta Metadata[T]) error { _ = "STUB: not implemented"; return nil }

// checkType verifies if the generic type used to create the object is the same as the type of the metadata file in bytes
func checkType[T Roles](data []byte) error { _ = "STUB: not implemented"; return nil }

// all okay
