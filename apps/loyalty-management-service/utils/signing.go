package utils

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"time"

	"go.mozilla.org/pkcs7"
)

type SigningInformation struct {
	SigningCert     *x509.Certificate
	AppleWWDRCACert *x509.Certificate
	PrivateKey      *rsa.PrivateKey
}

// VerifyCertificate checks if a certificate has expired
func VerifyCertificate(cert *x509.Certificate) error {
	_, err := cert.Verify(x509.VerifyOptions{Roots: x509.NewCertPool()})
	if err == nil {
		return nil
	}

	switch e := err.(type) {
	case x509.CertificateInvalidError:
		switch e.Reason {
		case x509.Expired:
			return errors.New("certificate has expired or is not yet valid")
		default:
			return err
		}
	case x509.UnknownAuthorityError:
		// Apple cert isn't in the cert pool
		// ignoring this error
		return nil
	default:
		return err
	}
}

func SignManifestFile(manifestBytes []byte, signingInfo *SigningInformation) ([]byte, error) {
	signedData, err := pkcs7.NewSignedData(manifestBytes)
	if err != nil {
		return nil, err
	}

	signingTimeAttr, err := createSigningTimeAttribute()
	if err != nil {
		return nil, err
	}
	signerInfoConfig := pkcs7.SignerInfoConfig{
		ExtraSignedAttributes: []pkcs7.Attribute{signingTimeAttr},
	}

	// Add the signer certificate and private key
	err = signedData.AddSigner(signingInfo.SigningCert, signingInfo.PrivateKey, signerInfoConfig)
	if err != nil {
		return nil, err
	}

	// Add the Apple WWDR certificate as an intermediate certificate
	signedData.AddCertificate(signingInfo.AppleWWDRCACert)

	// Detach the signature (like `openssl smime -binary`)
	signedData.Detach()

	// Sign the data and output as DER format (like `-outform DER`)
	return signedData.Finish()
}

func createSigningTimeAttribute() (pkcs7.Attribute, error) {
	signingTimeBytes, err := asn1.Marshal(time.Now().UTC())
	if err != nil {
		return pkcs7.Attribute{}, err
	}

	return pkcs7.Attribute{
		Type:  asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2},
		Value: signingTimeBytes,
	}, nil
}
