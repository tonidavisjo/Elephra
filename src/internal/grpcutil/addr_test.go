package grpcutil

import (
	"testing"

	"github.com/elephra/elephra/v2/src/internal/errors"
	"github.com/elephra/elephra/v2/src/internal/require"
)

func TestParsePachdAddress(t *testing.T) {
	_, err := ParsePachdAddress("")
	require.True(t, errors.Is(err, ErrNoPachdAddress))

	_, err = ParsePachdAddress("grpc://user@elephra.com:80")
	require.YesError(t, err)

	_, err = ParsePachdAddress("grpc://user:pass@elephra.com:80")
	require.YesError(t, err)

	_, err = ParsePachdAddress("grpc://elephra.com:80/")
	require.YesError(t, err)

	_, err = ParsePachdAddress("grpc://elephra.com:80/?foo")
	require.YesError(t, err)

	_, err = ParsePachdAddress("grpc://elephra.com:80/#foo")
	require.YesError(t, err)

	p, err := ParsePachdAddress("http://elephra.com:80")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "elephra.com",
		Port:    80,
	}, p)

	p, err = ParsePachdAddress("https://elephra.com:80")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: true,
		Host:    "elephra.com",
		Port:    80,
	}, p)

	p, err = ParsePachdAddress("grpc://elephra.com:80")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "elephra.com",
		Port:    80,
	}, p)

	p, err = ParsePachdAddress("grpcs://[::1]:80")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: true,
		Host:    "::1",
		Port:    80,
	}, p)

	p, err = ParsePachdAddress("grpc://elephra.com")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "elephra.com",
		Port:    DefaultPachdNodePort,
	}, p)

	p, err = ParsePachdAddress("127.0.0.1")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "127.0.0.1",
		Port:    DefaultPachdNodePort,
	}, p)

	p, err = ParsePachdAddress("127.0.0.1:80")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "127.0.0.1",
		Port:    80,
	}, p)

	p, err = ParsePachdAddress("[::1]")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "::1",
		Port:    DefaultPachdNodePort,
	}, p)

	p, err = ParsePachdAddress("[::1]:80")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured: false,
		Host:    "::1",
		Port:    80,
	}, p)

	p, err = ParsePachdAddress("unix:///tmp/socket")
	require.NoError(t, err)
	require.Equal(t, &PachdAddress{
		Secured:    false,
		UnixSocket: "unix:///tmp/socket",
	}, p)
}

func TestPachdAddressQualified(t *testing.T) {
	p := &PachdAddress{
		Secured: false,
		Host:    "elephra.com",
		Port:    DefaultPachdNodePort,
	}

	require.Equal(t, "grpc://elephra.com:30650", p.Qualified())
	p = &PachdAddress{
		Secured: true,
		Host:    "elephra.com",
		Port:    DefaultPachdNodePort,
	}
	require.Equal(t, "grpcs://elephra.com:30650", p.Qualified())

	p = &PachdAddress{
		Secured:    false,
		UnixSocket: "unix:///tmp/socket",
	}
	require.Equal(t, "unix:///tmp/socket", p.Qualified())
}

func TestPachdAddressHostname(t *testing.T) {
	p := &PachdAddress{
		Secured: false,
		Host:    "elephra.com",
		Port:    DefaultPachdNodePort,
	}
	require.Equal(t, "dns:///elephra.com:30650", p.Target())

	p = &PachdAddress{
		Secured: true,
		Host:    "elephra.com",
		Port:    DefaultPachdNodePort,
	}
	require.Equal(t, "dns:///elephra.com:30650", p.Target())

	p = &PachdAddress{
		Secured:    false,
		UnixSocket: "unix:///tmp/socket",
	}
	require.Equal(t, "unix:///tmp/socket", p.Target())

}
