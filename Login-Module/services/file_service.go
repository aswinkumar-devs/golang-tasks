package services

import (
	"Login-Module/repositories"
)


type FileService struct {
	UserRepo repositories.UserRepository
}

func (s *FileService) SaveFilePath(email, path string) error {
	return s.UserRepo.UpdateDocumentPath(email, path)
}