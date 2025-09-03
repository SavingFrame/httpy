package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaderParser(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid two headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	data = []byte("Host2: localhost:42069\r\n\r\n")
	n, _, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host2"])
	assert.Equal(t, 24, n)

	// Test Valid done
	headers = NewHeaders()
	data = []byte("\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 0, len(headers))
	assert.Equal(t, 0, n)
	assert.True(t, done)

	// Test key case insensitivity
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	data = []byte("Host: localhost:42070\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 1, len(headers))

	// Test key with invalid character
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Multiple values for a signle key
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 1, len(headers))
	data = []byte("Host: localhost:42070\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069, localhost:42070", headers["host"])
	assert.Equal(t, 1, len(headers))

	// Test: Valid with different specific characters in value
	headers = NewHeaders()
	_, _, err = headers.Parse([]byte("Host: localhost:42069\r\n"))
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 1, len(headers))
	_, _, err = headers.Parse([]byte("User-Agent: curl/7.81.0\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "curl/7.81.0", headers["user-agent"])
	assert.Equal(t, 2, len(headers))
	_, _, err = headers.Parse([]byte("Accept: */*\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "*/*", headers["accept"])
	assert.Equal(t, 3, len(headers))
}
