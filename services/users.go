package services

import "Hyperledger_Service/models"

func (s *IdentityService) GetAllAdminIdentities() (*[]models.Identity, error) {
	var listIdentities []models.Identity
	if err := s.DB.Find(&listIdentities).Error; err == nil {
		return &listIdentities, nil // already exists
	} else {
		return nil, err
	}
}
