package http

import (
	"crypto/tls"
	"crypto/x509"
	"os"
)

// TLS contains TLS configuration information.
type TLS struct {
	// Insecure specifies whether the client should verify the servers
	// cerficiate chain and host name.
	Insecure bool `json:"insecure"`

	// CA specifies the certfied authority file path.
	CAFile string `json:"caFile"`

	// CertFile specifies the certification file path.
	CertFile string `json:"certFile"`

	// KeyFile specifies the certification key file path.
	KeyFile string `json:"keyFile"`
}

// Empty returns whether the TLS configuration is empty.
func (t *TLS) Empty() bool {
	return t.CertFile == "" && t.KeyFile == "" && t.CAFile == ""
}

/*
Parse converts ktls.TLS structure into tls.Config structure.

Example:

	tls := ktls.TLS{
		Insecure: true,
		CAFile:   "/path1",
		CertFile: "/path2",
		KeyFile:  "/path3",
	}

	// parsed *tls.Config structure.
	cfg, err := tls.Parse()
	if err != nil {
		// handle error
	}
*/
func (t *TLS) Parse() (*tls.Config, error) {
	cfg := &tls.Config{
		InsecureSkipVerify: t.Insecure, //nolint:gosec // insecure configuration may be used for development purposes.
	}

	if t.CAFile != "" {
		ca, err := os.ReadFile(t.CAFile)
		if err != nil {
			return nil, err
		}

		cfg.InsecureSkipVerify = true

		cfg.RootCAs = x509.NewCertPool()
		cfg.RootCAs.AppendCertsFromPEM(ca)

		// Replace full validation with certificate chain validation:
		// https://golang.org/pkg/crypto/tls/#example_Config_verifyConnection
		cfg.VerifyConnection = func(cs tls.ConnectionState) error {
			opts := x509.VerifyOptions{
				Roots:         cfg.RootCAs,
				Intermediates: x509.NewCertPool(),
			}

			for _, cert := range cs.PeerCertificates[1:] {
				opts.Intermediates.AddCert(cert)
			}

			_, err := cs.PeerCertificates[0].Verify(opts)
			if err != nil {
				return err
			}

			return nil
		}
	}

	if t.CertFile != "" && t.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(t.CertFile, t.KeyFile)
		if err != nil {
			return nil, err
		}

		cfg.Certificates = append(cfg.Certificates, cert)
	}

	return cfg, nil
}
