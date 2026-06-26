package services

import (
	"errors"

	"Login-Module/models"
	"Login-Module/repositories"
)

type AdminService struct {
	UserRepo repositories.UserRepository
}

// Delete user (soft delete)
func (s *AdminService) DeleteUser(adminEmail, targetEmail string) error {

	//  Prevent master deleting himself
	if adminEmail == targetEmail {
		return errors.New("cannot delete yourself")
	}

	// Check master permission
	isMaster, err := s.UserRepo.IsMaster(adminEmail)
	if err != nil || !isMaster {
		return errors.New("only master can delete users")
	}

	return s.UserRepo.SoftDelete(targetEmail)
}

// Deactivate user
func (s *AdminService) DeactivateUser(adminEmail, targetEmail string) error {

	//  Prevent self-deactivation
	if adminEmail == targetEmail {
		return errors.New("cannot deactivate yourself")
	}

	isMaster, err := s.UserRepo.IsMaster(adminEmail)
	if err != nil || !isMaster {
		return errors.New("only master can deactivate users")
	}

	return s.UserRepo.Deactivate(targetEmail)
}



func (s *AdminService) GetAllUsers(adminEmail string, limit, skip int64, active *bool) ([]models.User, error) {
    // Verify master permissions
    isMaster, err := s.UserRepo.IsMaster(adminEmail)
    if err != nil || !isMaster {
        return nil, errors.New("only master can view users")
    }

    return s.UserRepo.GetAllUsers(limit, skip, active)
}
