// Package signer provides Aliyun ACS3-HMAC-SHA256 request signing using the
// Go standard library only (no cloud SDK dependency).
//
// Design constraints:
//   - Pure functions / small Config; no viper, env reads, or package singletons.
//   - The AccessKey Secret is used only as the HMAC key and never placed on the wire.
//   - Callers that currently embed a local ACS3 helper (e.g. go-kyc) may switch to
//     this package after a tagged go-aliyun release.
package signer
