package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// upstreamSquircleMergeSum is the sha256 of the Tailwind plugin the lockfile's
// @klinking/squircle installs, whose squircleMergeConfig twmerge.go ports. The
// plugin imports its constants from chunks named by their content's hash, so
// a change to those changes this file too.
const upstreamSquircleMergeSum = "8276cd5cb2c203a024a7ab3d26cc5a98a2157eeb44fd208ba3f78f54cfbde38e"

// TestSquircleMergeUpstreamUnchanged trips when a @klinking/squircle update
// changes the plugin the squircle merge rules are ported from, since nothing
// carries that change into the port but a person.
func TestSquircleMergeUpstreamUnchanged(t *testing.T) {
	r := require.New(t)
	upstream, err := os.ReadFile("../node_modules/@klinking/squircle/dist/tailwind/index.mjs")
	r.NoError(err, "@klinking/squircle is not installed; install the lockfile with vp install --frozen-lockfile from the repo root")
	sum := sha256.Sum256(upstream)
	r.Equal(upstreamSquircleMergeSum, hex.EncodeToString(sum[:]), "@klinking/squircle's tailwind/index.mjs changed upstream, and twmerge.go ports its squircleMergeConfig: carry any change to the merge rules into the port, then record the new hash here")
}
