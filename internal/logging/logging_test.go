package logging

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitialize_ValidLevel(t *testing.T) {
	logger, err := Initialize("info")

	require.NoError(t, err)
	require.NotNil(t, logger)

	assert.True(t, logger.Handler().Enabled(context.Background(), slog.LevelInfo))
	assert.False(t, logger.Handler().Enabled(context.Background(), slog.LevelDebug))
}

func TestInitialize_LevelControlsVerbosity(t *testing.T) {
	logger, err := Initialize("error")

	require.NoError(t, err)
	require.NotNil(t, logger)

	assert.True(t, logger.Handler().Enabled(context.Background(), slog.LevelError))
	assert.False(t, logger.Handler().Enabled(context.Background(), slog.LevelInfo))
}

func TestInitialize_InvalidLevelReturnsError(t *testing.T) {
	logger, err := Initialize("not-a-real-level")

	require.Error(t, err)
	assert.Nil(t, logger)
}
