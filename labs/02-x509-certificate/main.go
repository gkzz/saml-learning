package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"log"
	"math/big"
	"time"
)

func main() {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "Step 1 lab signing key"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		log.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("parsed certificate: %s, public key: %s\n", cert.Subject.CommonName, cert.PublicKeyAlgorithm)

	roots := x509.NewCertPool()
	options := x509.VerifyOptions{
		Roots:       roots,
		CurrentTime: now,
		KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}
	_, err = cert.Verify(options)
	var unknown x509.UnknownAuthorityError
	if !errors.As(err, &unknown) {
		log.Fatalf("expected unknown authority, got %v", err)
	}
	fmt.Println("empty trust store: rejected")

	// In this lab, the certificate originates from our own key generation.
	// The verifier explicitly chooses that certificate as its trust anchor.
	roots.AddCert(cert)
	if _, err := cert.Verify(options); err != nil {
		log.Fatalf("explicitly trusted certificate: %v", err)
	}
	fmt.Println("configured trust anchor: accepted")

	options.CurrentTime = cert.NotAfter.Add(time.Second)
	_, err = cert.Verify(options)
	var invalid x509.CertificateInvalidError
	if !errors.As(err, &invalid) || invalid.Reason != x509.Expired {
		log.Fatalf("expected expired certificate, got %v", err)
	}
	fmt.Println("after expiration: rejected")
}
