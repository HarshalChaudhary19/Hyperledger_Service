package services

import (
	"Hyperledger_Service/models"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// validateAdminMSP returns nil if path contains required MSP files
func validateAdminMSP(path string) error {
	signCert := filepath.Join(path, "signcerts", "cert.pem")
	if _, err := os.Stat(signCert); err != nil {
		return fmt.Errorf("missing signcerts/cert.pem")
	}
	keyDir := filepath.Join(path, "keystore")
	entries, err := os.ReadDir(keyDir)
	if err != nil {
		return fmt.Errorf("keystore not accessible: %v", err)
	}
	if len(entries) == 0 {
		return fmt.Errorf("no key file in keystore")
	}
	return nil
}

// getBootstrapAdminHomeAuto tries multiple places and returns the first valid path
func getBootstrapAdminHomeAuto(org string) (string, error) {
	// 1) If env provided, try that first
	fmt.Println("Env variable", os.Getenv("BOOTSTRAP_ADMIN_HOME"))
	if v := os.Getenv("BOOTSTRAP_ADMIN_HOME"); v != "" {
		candidate := filepath.Join(v) // allow env to be full MSP or base path
		// if env points to base like ".../org1" fine; if env points to parent dir, join org
		if _, err := os.Stat(filepath.Join(candidate, "signcerts")); err != nil {
			// maybe env is one level up, try join with org
			candidate = filepath.Join(candidate, org)
		}
		if err := validateAdminMSP(candidate); err == nil {
			return candidate, nil
		}
	}

	// 2) Current working directory
	cwd, err := os.Getwd()
	if err == nil {
		cands := []string{
			filepath.Join(cwd, "certs", "bootstrap-admin", org),
			filepath.Join(cwd, "..", "certs", "bootstrap-admin", org),
			filepath.Join(cwd, "..", "fabric", "certs", "bootstrap-admin", org),
		}
		for _, cand := range cands {
			if err := validateAdminMSP(cand); err == nil {
				abs, _ := filepath.Abs(cand)
				return abs, nil
			}
		}
	}

	// 3) Executable dir (if app launched from any folder)
	if ex, err := os.Executable(); err == nil {
		exDir := filepath.Dir(ex)
		cands := []string{
			filepath.Join(exDir, "certs", "bootstrap-admin", org),
			filepath.Join(exDir, "..", "certs", "bootstrap-admin", org),
			filepath.Join(exDir, "..", "fabric", "certs", "bootstrap-admin", org),
		}
		for _, cand := range cands {
			if err := validateAdminMSP(cand); err == nil {
				abs, _ := filepath.Abs(cand)
				return abs, nil
			}
		}
	}

	return "", fmt.Errorf("bootstrap admin MSP not found in any candidate locations; set BOOTSTRAP_ADMIN_HOME or place MSP at certs/bootstrap-admin/%s", org)
}

func getBootstrapAdminHomeAuto2(org string) (string, error) {
	// 1) If env provided, try that first
	fmt.Println("Env variable", os.Getenv("BOOTSTRAP_ADMIN_HOME_ORG2"))
	if v := os.Getenv("BOOTSTRAP_ADMIN_HOME"); v != "" {
		candidate := filepath.Join(v) // allow env to be full MSP or base path
		// if env points to base like ".../org1" fine; if env points to parent dir, join org
		if _, err := os.Stat(filepath.Join(candidate, "signcerts")); err != nil {
			// maybe env is one level up, try join with org
			candidate = filepath.Join(candidate, org)
		}
		if err := validateAdminMSP(candidate); err == nil {
			return candidate, nil
		}
	}

	// 2) Current working directory
	cwd, err := os.Getwd()
	if err == nil {
		cands := []string{
			filepath.Join(cwd, "certs", "bootstrap-admin", org),
			filepath.Join(cwd, "..", "certs", "bootstrap-admin", org),
			filepath.Join(cwd, "..", "fabric", "certs", "bootstrap-admin", org),
		}
		for _, cand := range cands {
			if err := validateAdminMSP(cand); err == nil {
				abs, _ := filepath.Abs(cand)
				return abs, nil
			}
		}
	}

	// 3) Executable dir (if app launched from any folder)
	if ex, err := os.Executable(); err == nil {
		exDir := filepath.Dir(ex)
		cands := []string{
			filepath.Join(exDir, "certs", "bootstrap-admin", org),
			filepath.Join(exDir, "..", "certs", "bootstrap-admin", org),
			filepath.Join(exDir, "..", "fabric", "certs", "bootstrap-admin", org),
		}
		for _, cand := range cands {
			if err := validateAdminMSP(cand); err == nil {
				abs, _ := filepath.Abs(cand)
				return abs, nil
			}
		}
	}

	return "", fmt.Errorf("bootstrap admin MSP not found in any candidate locations; set BOOTSTRAP_ADMIN_HOME or place MSP at certs/bootstrap-admin/%s", org)
}

func decryptAESGCM(key, ct []byte) ([]byte, error) {
	if len(ct) < 12 {
		return nil, errors.New("ciphertext too short")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := aesgcm.NonceSize()
	if len(ct) < nonceSize {
		return nil, errors.New("ciphertext too short for nonce")
	}
	nonce, ciphertext := ct[:nonceSize], ct[nonceSize:]
	pt, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return pt, nil
}

// createTempAdminHomeFromIdentity:
// - decrypts admin.KeyPEMEnc using encryptionKey
// - writes files to a unique temp directory with structure msp/signcerts/cert.pem and msp/keystore/priv_sk
// - returns path and a cleanup func
func createTempAdminHomeFromIdentity(admin models.Identity, encryptionKey []byte) (string, func(), error) {
	keyPEM, err := decryptAESGCM(encryptionKey, admin.KeyPEMEnc)
	if err != nil {
		return "", nil, fmt.Errorf("failed to decrypt admin key: %v", err)
	}
	basePath := `D:\Projects\Hyperledger Service\temp-certs`
	tmpDir, err := os.MkdirTemp(basePath, "admin-home-*")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create tmp dir: %v", err)
	}

	mspDir := filepath.Join(tmpDir, "msp")
	signDir := filepath.Join(mspDir, "signcerts")
	keyDir := filepath.Join(mspDir, "keystore")
	if err := os.MkdirAll(signDir, 0o700); err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, err
	}
	if err := os.MkdirAll(keyDir, 0o700); err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, err
	}

	// write cert
	certPath := filepath.Join(signDir, "cert.pem")
	if err := os.WriteFile(certPath, admin.CertPEM, 0o644); err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, err
	}

	// write private key
	keyPath := filepath.Join(keyDir, "priv_sk")
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, err
	}

	cleanup := func() { os.RemoveAll(tmpDir) }
	return tmpDir, cleanup, nil
}
