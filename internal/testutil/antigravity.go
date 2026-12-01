// Package testutil provides fixtures shared by integration test packages.
package testutil

import (
	"crypto/sha256"
	"encoding/hex"
)

// AntigravityResponsesFixtureReplayKey derives the expected credential ledger
// key for the access-token-only Responses fixtures (no caller API key). It is
// intentionally independent of the production key builder so the tests detect
// a regression to unscoped storage.
func AntigravityResponsesFixtureReplayKey(authID, accessToken, projectID, sessionID string) string {
	grant := sha256.Sum256([]byte("\x00" + accessToken))
	scope := sha256.Sum256([]byte("id:" + authID + "\x00grant:" + hex.EncodeToString(grant[:8]) + "\x00" + projectID))
	return "auth:" + hex.EncodeToString(scope[:]) + ":responses:" + sessionID
}
