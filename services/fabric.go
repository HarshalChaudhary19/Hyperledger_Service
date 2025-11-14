// service/identity_service.go
package services

import (
	"Hyperledger_Service/fabric"
	"Hyperledger_Service/models"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"

	"gorm.io/gorm"
)

type IdentityServiceI interface {
	RegisterUser(context.Context, string, string, string) (*models.Identity, error)
	RegisterAdmin(context.Context, string, string, string, string, string) (*models.Identity, error)
	GetAllAdminIdentities() (*[]models.Identity, error)
	DeleteAdmins() error
}

type IdentityService struct {
	DB *gorm.DB
	// KMS key for encryption; in prod use KMS
	EncryptionKey        []byte
	CAUrl                string
	CA_TLS_CertPath      string
	WorkDir              string
	CAUrlorg2            string //New
	CA_TLS_CertPAth_Org2 string //New
	WorkDirorg2          string //New
}

func NewUserService(encryptionKey []byte, caUrl string, caUrlorg2 string, caTLSCertPathorg2 string, workDirorg2 string, ca_tls_certpath string, workdir string, db *gorm.DB) IdentityServiceI {
	return &IdentityService{EncryptionKey: encryptionKey, CAUrl: caUrl, CA_TLS_CertPath: ca_tls_certpath, WorkDir: workdir,
		CAUrlorg2: caUrlorg2, CA_TLS_CertPAth_Org2: caTLSCertPathorg2,
		WorkDirorg2: workDirorg2, DB: db}
}

func (s *IdentityService) RegisterUser(ctx context.Context, enrollID, enrollSecret, org string) (*models.Identity, error) {
	// 1. Check DB
	// var existing models.Identity
	// if err := s.DB.Where("enrollment_id = ?", enrollID).First(&existing).Error; err == nil {
	// 	return &existing, nil // already exists
	// } else if !errors.Is(err, gorm.ErrRecordNotFound) {
	// 	return nil, err
	// }
	var admin models.Identity
	if err := s.DB.Where("org = ? AND is_admin = true", org).First(&admin).Error; err != nil {
		return nil, fmt.Errorf("no admin found for org %s: %v", org, err)
	}
	var mspID string
	var affiliation string
	if org == "org1" {
		mspID = "Org1MSP"
		affiliation = "org1.department1"
	} else {
		mspID = "Org2MSP"
		affiliation = "org2.department1"
	}
	fmt.Println("Identity got", admin)
	adminHome, cleanup, err := createTempAdminHomeFromIdentity(admin, s.EncryptionKey)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	// 2. Register & enroll with CA (using CLI helper)
	certPEM, keyPEM, err := fabric.RegisterAndEnrollWithCLI(enrollID, enrollSecret, org, mspID, s.CAUrl, s.CA_TLS_CertPath, s.WorkDir, affiliation, adminHome)
	if err != nil {
		return nil, err
	}

	// 3. Encrypt private key
	enc, err := encryptAESGCM(s.EncryptionKey, keyPEM)
	if err != nil {
		return nil, err
	}

	identity := models.Identity{
		EnrollmentID: enrollID,
		Org:          org,
		MSPID:        mspID,
		Affiliation:  affiliation,
		CertPEM:      certPEM,
		KeyPEMEnc:    enc,
	}
	// if err := s.DB.Create(&identity).Error; err != nil {
	// 	return nil, err
	// }

	return &identity, nil
}

func (s *IdentityService) RegisterAdmin(ctx context.Context, enrollID, enrollSecret, org, mspID, affiliation string) (*models.Identity, error) {
	// 1. Check DB if admin already exists
	var existing models.Identity
	if err := s.DB.Where("enrollment_id = ? AND is_admin = true AND org = ?", enrollID, org).First(&existing).Error; err == nil {
		return &existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("1")
		return nil, err
	}

	//Changed Code
	var bootstrapAdminHome string
	var err error
	var CAUrl string
	var CA_TLS_CertPath string
	var WorkDir string
	// var CA_TLS_CertPath string
	// var WorkDir string
	if org == "org1" {
		fmt.Println("From org1")
		CAUrl = s.CAUrl
		CA_TLS_CertPath = s.CA_TLS_CertPath
		WorkDir = s.WorkDir
		bootstrapAdminHome, err = getBootstrapAdminHomeAuto(org)
		if err != nil {
			fmt.Println("222222")
			return nil, fmt.Errorf("bootstrap admin home not found: %v", err)
		}
	} else {
		fmt.Println("From org2")
		CAUrl = s.CAUrlorg2
		CA_TLS_CertPath = s.CA_TLS_CertPAth_Org2
		WorkDir = s.WorkDirorg2
		bootstrapAdminHome, err = getBootstrapAdminHomeAuto2(org)
		if err != nil {
			fmt.Println("111111")
			return nil, fmt.Errorf("bootstrap admin home not found: %v", err)
		}
	}
	//Changed Code end
	fmt.Println("Hello")
	fmt.Println("BootstrapAdminHome", bootstrapAdminHome)
	// 2. Register & enroll admin through--- fabric-ca-client
	certPEM, keyPEM, err := fabric.RegisterAdmin(enrollID, enrollSecret, org, mspID, CAUrl, CA_TLS_CertPath, WorkDir, affiliation, bootstrapAdminHome)
	if err != nil {
		fmt.Println("3....")
		// fmt.Println("Error here", err.Error())
		fmt.Println("certPEM", string(certPEM))
		fmt.Println("keyPEM", string(keyPEM))
		return nil, fmt.Errorf("admin registration failed: %v", err)
	}

	// 3. Encrypt private key
	encKey, err := encryptAESGCM(s.EncryptionKey, keyPEM)
	if err != nil {
		fmt.Println("4")
		return nil, err
	}

	admin := models.Identity{
		EnrollmentID: enrollID,
		Org:          org,
		MSPID:        mspID,
		Affiliation:  affiliation,
		CertPEM:      certPEM,
		KeyPEMEnc:    encKey,
		IsAdmin:      true,
	}
	if err := s.DB.Create(&admin).Error; err != nil {
		fmt.Println("5")
		return nil, err
	}

	return &admin, nil
}

func (s *IdentityService) DeleteAdmins() error {
	if err := s.DB.Where("is_admin = ?", true).Delete(&models.Identity{}).Error; err != nil {
		fmt.Println("Failed to delete admins:", err)
		return err
	}
	return nil
}

func encryptAESGCM(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesgcm.NonceSize())
	// use crypto/rand to fill nonce
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ct := aesgcm.Seal(nonce, nonce, plaintext, nil)
	return ct, nil
}
