package logging

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestInitialize_ValidLevel(t *testing.T) {
	logger, err := Initialize("info")

	require.NoError(t, err)
	require.NotNil(t, logger)
	defer logger.Sync()

	assert.True(t, logger.Core().Enabled(zapcore.InfoLevel))
	assert.False(t, logger.Core().Enabled(zapcore.DebugLevel))
}

func TestInitialize_LevelControlsVerbosity(t *testing.T) {
	logger, err := Initialize("error")

	require.NoError(t, err)
	require.NotNil(t, logger)
	defer logger.Sync()

	assert.True(t, logger.Core().Enabled(zapcore.ErrorLevel))
	assert.False(t, logger.Core().Enabled(zapcore.InfoLevel))
}

func TestInitialize_InvalidLevelReturnsError(t *testing.T) {
	logger, err := Initialize("not-a-real-level")

	require.Error(t, err)
	assert.Nil(t, logger)
}
