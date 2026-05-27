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

// Define TUF error types used inside the new modern implementation.
// The names chosen for TUF error types should start in 'Err' except where
// there is a good reason not to, and provide that reason in those cases.

// Repository errors

// ErrRepository - an error with a repository's state, such as a missing file.
// It covers all exceptions that come from the repository side when
// looking from the perspective of users of metadata API or client
type ErrRepository struct {
	Msg string
}

func (e *ErrRepository) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrRepository) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrUnsignedMetadata - An error about metadata object with insufficient threshold of signatures
type ErrUnsignedMetadata struct {
	Msg string
}

func (e *ErrUnsignedMetadata) Error() string { _ = "STUB: not implemented"; return "" }

// ErrUnsignedMetadata is a subset of ErrRepository
func (e *ErrUnsignedMetadata) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrBadVersionNumber - An error for metadata that contains an invalid version number
type ErrBadVersionNumber struct {
	Msg string
}

func (e *ErrBadVersionNumber) Error() string { _ = "STUB: not implemented"; return "" }

// ErrBadVersionNumber is a subset of ErrRepository
func (e *ErrBadVersionNumber) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrEqualVersionNumber - An error for metadata containing a previously verified version number
type ErrEqualVersionNumber struct {
	Msg string
}

func (e *ErrEqualVersionNumber) Error() string { _ = "STUB: not implemented"; return "" }

// ErrEqualVersionNumber is a subset of both ErrRepository and ErrBadVersionNumber
func (e *ErrEqualVersionNumber) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrExpiredMetadata - Indicate that a TUF Metadata file has expired
type ErrExpiredMetadata struct {
	Msg string
}

func (e *ErrExpiredMetadata) Error() string { _ = "STUB: not implemented"; return "" }

// ErrExpiredMetadata is a subset of ErrRepository
func (e *ErrExpiredMetadata) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrLengthOrHashMismatch - An error while checking the length and hash values of an object
type ErrLengthOrHashMismatch struct {
	Msg string
}

func (e *ErrLengthOrHashMismatch) Error() string { _ = "STUB: not implemented"; return "" }

// ErrLengthOrHashMismatch is a subset of ErrRepository
func (e *ErrLengthOrHashMismatch) Is(target error) bool { _ = "STUB: not implemented"; return false }

// Download errors

// ErrDownload - An error occurred while attempting to download a file
type ErrDownload struct {
	Msg string
}

func (e *ErrDownload) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrDownload) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrDownloadLengthMismatch - Indicate that a mismatch of lengths was seen while downloading a file
type ErrDownloadLengthMismatch struct {
	Msg string
}

func (e *ErrDownloadLengthMismatch) Error() string { _ = "STUB: not implemented"; return "" }

// ErrDownloadLengthMismatch is a subset of ErrDownload
func (e *ErrDownloadLengthMismatch) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ErrDownloadHTTP - Returned by Fetcher interface implementations for HTTP errors
type ErrDownloadHTTP struct {
	StatusCode int
	URL        string
}

func (e *ErrDownloadHTTP) Error() string { _ = "STUB: not implemented"; return "" }

// ErrDownloadHTTP is a subset of ErrDownload
func (e *ErrDownloadHTTP) Is(target error) bool { _ = "STUB: not implemented"; return false }

// ValueError
type ErrValue struct {
	Msg string
}

func (e *ErrValue) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrValue) Is(err error) bool { _ = "STUB: not implemented"; return false }

// TypeError
type ErrType struct {
	Msg string
}

func (e *ErrType) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrType) Is(err error) bool { _ = "STUB: not implemented"; return false }

// RuntimeError
type ErrRuntime struct {
	Msg string
}

func (e *ErrRuntime) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrRuntime) Is(err error) bool { _ = "STUB: not implemented"; return false }
