package main

import (
	"crypto/md5"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// The following examples are INTENTIONALLY INSECURE TEST FIXTURES.
// They are included to help validate QShield SAST/security detection.
// Do not copy these patterns into production code.

// Finding: hardcoded credential / secret.
// This is a fake placeholder and is not a real credential.
const demoAPIKey = "qshield-test-only-not-a-real-secret-12345"

// Finding: weak cryptographic hash (MD5).
func weakModelFingerprint(data []byte) string {
	sum := md5.Sum(data)
	return fmt.Sprintf("%x", sum)
}

// Finding: TLS certificate verification disabled.
func insecureTestHTTPClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // #nosec G402 -- intentionally vulnerable scanner fixture
		},
	}
}

// Finding: path traversal risk when an untrusted value is used as a file name.
// The function is not called by main; it exists only as a static-analysis fixture.
func unsafeModelPath(baseDir, userSuppliedName string) string {
	return filepath.Join(baseDir, userSuppliedName)
}

// Finding: overly broad file permissions for a file that may contain model data.
func writeModelArtifactInsecurely(path string, data []byte) error {
	return os.WriteFile(path, data, 0o777)
}
