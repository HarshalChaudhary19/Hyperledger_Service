package fabric

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// generateRandomSuffix returns a short random hex suffix
func generateRandomSuffix() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// RegisterAdmin registers (via admin registrar) and enrolls a new admin identity.
// adminHome: path to the existing admin's FABRIC_CA_CLIENT_HOME (used to run register).
// caURL: e.g. "https://ca-org1.example.com:7054"
// tlsCAPath: path to CA TLS cert (PEM) - used with --tls.certfiles
func RegisterAdmin(enrollID, enrollSecret, org, mspID, caURL, tlsCAPath, workdir, affiliation, adminHome string) ([]byte, []byte, error) {
	suffix := generateRandomSuffix()
	fmt.Println("AdminPath", adminHome)
	adminMsp := filepath.Join(workdir, enrollID+"-msp-"+suffix)
	defer os.RemoveAll(adminMsp)
	if err := os.MkdirAll(adminMsp, 0o700); err != nil {
		fmt.Println("11")
		return nil, nil, err
	}

	// Prepare env with FABRIC_CA_CLIENT_HOME set to adminHome so register runs as that admin
	env := append(os.Environ(), "FABRIC_CA_CLIENT_HOME="+adminHome)
	fmt.Println("adminMsp", adminMsp)
	fmt.Println("enrollID", enrollID)
	fmt.Println("enrollSecret", enrollSecret)
	fmt.Println("affiliation", affiliation)
	fmt.Println("caURL", caURL)
	fmt.Println("tlsCAPath", tlsCAPath)
	attrs := "hf.Registrar.Roles=*,hf.Revoker=true,hf.Registrar.DelegateRoles=*"
	// Register new admin using existing admin credentials (adminHome must contain enrolled admin)
	regCmd := exec.Command("fabric-ca-client", "register",
		"--id.name", enrollID,
		"--id.secret", enrollSecret,
		"--id.type", "admin", // mark as admin
		"--id.affiliation", affiliation,
		"--id.attrs", attrs,
		"-u", caURL,
		"--tls.certfiles", tlsCAPath,
	)
	regCmd.Env = env
	out, err := regCmd.CombinedOutput()
	if err != nil {
		fmt.Println("22")
		return nil, nil, fmt.Errorf("register failed: %v - %s", err, string(out))
	}

	// Enroll new admin to get certificates
	enrollURL := fmt.Sprintf("https://%s:%s@%s", enrollID, enrollSecret, caURL[len("https://"):])
	enrollCmd := exec.Command("fabric-ca-client", "enroll",
		"-u", enrollURL,
		"-M", adminMsp,
		"--tls.certfiles", tlsCAPath,
	)
	enrollCmd.Env = os.Environ() // enroll runs as the new identity; no adminHome needed
	out, err = enrollCmd.CombinedOutput()
	if err != nil {
		fmt.Println("33")
		return nil, nil, fmt.Errorf("enroll failed: %v - %s", err, string(out))
	}

	certPEM, err := os.ReadFile(filepath.Join(adminMsp, "signcerts", "cert.pem"))
	if err != nil {
		fmt.Println("44")
		return nil, nil, err
	}

	keyFiles, err := os.ReadDir(filepath.Join(adminMsp, "keystore"))
	if err != nil {
		fmt.Println("55")
		return nil, nil, err
	}
	if len(keyFiles) == 0 {
		fmt.Println("66")
		return nil, nil, fmt.Errorf("no key found in keystore")
	}
	keyPEM, err := os.ReadFile(filepath.Join(adminMsp, "keystore", keyFiles[0].Name()))
	if err != nil {
		fmt.Println("77")
		return nil, nil, err
	}

	return certPEM, keyPEM, nil
}

// RegisterAndEnrollWithCLI registers a normal client (type=client) and enrolls it.
// adminHome: path to admin's FABRIC_CA_CLIENT_HOME used to perform the register step.
func RegisterAndEnrollWithCLI(enrollID, enrollSecret, org, mspID, caURL, tlsCAPath, workdir, affiliation, adminHome string) (certPEM, keyPEM []byte, err error) {
	suffix := generateRandomSuffix()
	userMsp := filepath.Join(workdir, enrollID+"-msp-"+suffix)
	defer os.RemoveAll(userMsp)
	if err := os.MkdirAll(userMsp, 0o700); err != nil {
		return nil, nil, err
	}
	fmt.Println("Checking")
	// Use adminHome so fabric-ca-client register is executed by admin (FABRIC_CA_CLIENT_HOME)
	env := append(os.Environ(), "FABRIC_CA_CLIENT_HOME="+adminHome)
	fmt.Println("enrollID", enrollID)
	fmt.Println("enrollSecret", enrollSecret)
	fmt.Println("affiliation", affiliation)
	fmt.Println("caURL", caURL)
	fmt.Println("tlsCAPath", tlsCAPath)
	regCmd := exec.Command("fabric-ca-client", "register",
		"--id.name", enrollID,
		"--id.secret", enrollSecret,
		"--id.type", "client",
		"--id.affiliation", affiliation,
		"-u", caURL,
		"--tls.certfiles", tlsCAPath,
	)
	fmt.Println("Testing at night 1")
	regCmd.Env = env
	out, err := regCmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("register failed: %v - %s", err, string(out))
	}

	enrollURL := fmt.Sprintf("https://%s:%s@%s", enrollID, enrollSecret, caURL[len("https://"):])
	enrollCmd := exec.Command("fabric-ca-client", "enroll",
		"-u", enrollURL,
		"-M", userMsp,
		"--tls.certfiles", tlsCAPath,
	)
	enrollCmd.Env = os.Environ()
	out, err = enrollCmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("enroll failed: %v - %s", err, string(out))
	}
	fmt.Println("Testing at night 2")
	certPath := filepath.Join(userMsp, "signcerts", "cert.pem")
	certPEM, err = os.ReadFile(certPath)
	if err != nil {
		return nil, nil, err
	}
	keyDir := filepath.Join(userMsp, "keystore")
	keys, err := os.ReadDir(keyDir)
	if err != nil {
		return nil, nil, err
	}
	fmt.Println("Testing at night 3")
	if len(keys) == 0 {
		return nil, nil, fmt.Errorf("no key found in keystore")
	}
	keyPEM, err = os.ReadFile(filepath.Join(keyDir, keys[0].Name()))
	if err != nil {
		return nil, nil, err
	}

	return certPEM, keyPEM, nil
}
