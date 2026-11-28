package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
	"log"
)

func main() {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	publicKey := &privateKey.PublicKey

	message := []byte("user=alice")
	digest := sha256.Sum256(message)
	signature, err := rsa.SignPKCS1v15(nil, privateKey, crypto.SHA256, digest[:])
	if err != nil {
		log.Fatal(err)
	}
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, digest[:], signature); err != nil {
		log.Fatalf("original message: %v", err)
	}
	fmt.Printf("original digest: %x\n", digest)
	fmt.Println("original message: accepted")

	changed := sha256.Sum256([]byte("user=Alice"))
	fmt.Printf("changed digest:  %x\n", changed)
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, changed[:], signature); err == nil {
		log.Fatal("changed message unexpectedly accepted")
	}
	fmt.Println("changed message: rejected")
}
