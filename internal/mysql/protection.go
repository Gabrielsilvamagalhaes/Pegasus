package mysql

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"

	driverlib "github.com/go-sql-driver/mysql"
)

// Protection says what keeps others from reading along.
//
//	settings.Protection = mysql.Verified
type Protection string

// The kinds of protection.
const (
	// InsideSSH is for a connection that SSH carries. TLS is used when the server offers
	// it, for one that insists, and the certificate is not checked.
	InsideSSH Protection = "inside_ssh"
	// Verified is TLS with a certificate that this computer trusts.
	Verified Protection = "verified"
	// OwnCertificate is TLS with a certificate that Settings.Certificate vouches for.
	OwnCertificate Protection = "own_certificate"
	// Unprotected sends everything as it is.
	Unprotected Protection = "none"
)

var errNoCertificate = errors.New("no certificate in the file: expected PEM")

func protect(config *driverlib.Config, settings Settings) error {
	switch settings.Protection {
	case InsideSSH:
		// #nosec G402: SSH protects this connection, and checked who the server is.
		config.TLS = &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}
		config.AllowFallbackToPlaintext = true
	case Verified:
		config.TLS = &tls.Config{ServerName: settings.Address, MinVersion: tls.VersionTLS12}
	case OwnCertificate:
		roots, err := readCertificates(settings.Certificate)
		if err != nil {
			params := map[string]string{paramMessage: err.Error()}
			return &Failure{Kind: NotEncrypted, Params: params, cause: err}
		}
		config.TLS = trusting(roots, settings.Address)
	case Unprotected:
	default:
		return fmt.Errorf("invalid protection %q: expected inside_ssh, verified, own_certificate or none", settings.Protection)
	}
	return nil
}

// trusting accepts the certificates that roots vouch for. The ones that MySQL makes for
// itself name no address at all, which Go refuses, so the address is checked only for a
// certificate that names some.
func trusting(roots *x509.CertPool, address string) *tls.Config {
	return &tls.Config{
		// #nosec G402: VerifyConnection takes the place of the check that this turns off.
		InsecureSkipVerify: true, ServerName: address, MinVersion: tls.VersionTLS12,
		VerifyConnection: func(state tls.ConnectionState) error {
			options := x509.VerifyOptions{Roots: roots, Intermediates: x509.NewCertPool()}
			for _, issuer := range state.PeerCertificates[1:] {
				options.Intermediates.AddCert(issuer)
			}
			presented := state.PeerCertificates[0]
			if len(presented.DNSNames) > 0 || len(presented.IPAddresses) > 0 {
				options.DNSName = address
			}
			_, err := presented.Verify(options)
			return err
		},
	}
}

func readCertificates(path string) (*x509.CertPool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(content) {
		return nil, fmt.Errorf("%w: %q", errNoCertificate, path)
	}
	return roots, nil
}
