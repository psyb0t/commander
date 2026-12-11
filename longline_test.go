package commander

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	commonerrors "github.com/psyb0t/common-go/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	longLineBytes      = 200000
	longLineRunes      = 70000
	stderrLineCount    = 5000
	stderrLineBytes    = 100
	longLineExitCode   = 3
	longLineAfterLine  = "after"
	stderrLastLineMark = "last-stderr-line"
)

func TestStream_LongLineIsDeliveredInPieces(t *testing.T) {
	out := make(chan string, streamTestBuffer)

	proc, err := New().Start(
		context.Background(),
		"sh",
		[]string{"-c", "head -c " + strconv.Itoa(longLineBytes) +
			" /dev/zero | tr '\\0' 'x'; echo; echo " + longLineAfterLine},
		WithStream(out, nil),
	)
	require.NoError(t, err)

	waitDone := make(chan error, 1)

	go func() { waitDone <- proc.Wait() }()

	got := collectLines(t, out)
	require.NoError(t, <-waitDone)
	require.NotEmpty(t, got)

	// Output after the long line still arrives.
	assert.Equal(t, longLineAfterLine, got[len(got)-1])

	pieces := got[:len(got)-1]
	for _, piece := range pieces {
		assert.LessOrEqual(t, len(piece), maxOutputLineBytes)
	}

	assert.Equal(t, strings.Repeat("x", longLineBytes),
		strings.Join(pieces, ""))
}

func TestStream_LongMultibyteLineSplitsOnRuneBoundaries(t *testing.T) {
	out := make(chan string, streamTestBuffer)

	proc, err := New().Start(
		context.Background(),
		"sh",
		[]string{"-c", "yes é | head -n " + strconv.Itoa(longLineRunes) +
			" | tr -d '\\n'; echo"},
		WithStream(out, nil),
	)
	require.NoError(t, err)

	waitDone := make(chan error, 1)

	go func() { waitDone <- proc.Wait() }()

	got := collectLines(t, out)
	require.NoError(t, <-waitDone)
	require.Greater(t, len(got), 1, "the line is longer than one piece")

	for _, piece := range got {
		assert.True(t, utf8.ValidString(piece),
			"a piece never ends inside a character")
	}

	assert.Equal(t, strings.Repeat("é", longLineRunes), strings.Join(got, ""))
}

func TestWait_FailedExitKeepsOnlyTheEndOfStderr(t *testing.T) {
	line := strings.Repeat("e", stderrLineBytes)

	proc, err := New().Start(
		context.Background(),
		"sh",
		[]string{"-c", "i=0; while [ $i -lt " + strconv.Itoa(stderrLineCount) +
			" ]; do echo " + line + " >&2; i=$((i+1)); done; echo " +
			stderrLastLineMark + " >&2; exit " +
			strconv.Itoa(longLineExitCode)},
	)
	require.NoError(t, err)

	waitErr := proc.Wait()
	require.Error(t, waitErr)
	require.ErrorIs(t, waitErr, commonerrors.ErrFailed)

	var exitErr *ExitError
	require.True(t, errors.As(waitErr, &exitErr))
	assert.Equal(t, longLineExitCode, exitErr.Code)

	message := waitErr.Error()
	assert.Contains(t, message, "(exit "+strconv.Itoa(longLineExitCode)+"): ")
	assert.Contains(t, message, stderrLastLineMark,
		"the last stderr line is kept")
	assert.Less(t, len(message), stderrLineCount*stderrLineBytes,
		"the error does not hold every stderr line")
	assert.LessOrEqual(t, len(exitErr.Stderr), maxStderrTailBytes)
}
