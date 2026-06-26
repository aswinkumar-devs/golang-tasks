package services

import (
	"errors"
	"time"

	"Login-Module/models"
	"Login-Module/repositories"
	"Login-Module/utils"

	"golang.org/x/crypto/bcrypt"
)

type OTPService struct {
	OTPRepo  repositories.OTPRepository
	UserRepo repositories.UserRepository
}

func (s *OTPService) SendOTP(email string) error {

	// check user exists
	user, _ := s.UserRepo.FindByEmail(email)
	if user == nil {
		return errors.New("user not found")
	}

	otp := utils.GenerateOTP()

	// hash OTP
	hashed, _ := bcrypt.GenerateFromPassword([]byte(otp), 10)

	otpData := models.OTP{
		Email:     email,
		OTP:       string(hashed),
		ExpiresAt: time.Now().Add(5 * time.Minute),
		Verified:  false,
	}

	err := s.OTPRepo.SaveOTP(otpData)
	if err != nil {
		return err
	}

	// send email
	return utils.SendEmail(email, otp)
}


func (s *OTPService) VerifyOTP(email, inputOTP string) error {

	record, err := s.OTPRepo.FindByEmail(email)
	if err != nil {
		return errors.New("invalid or expired OTP")
	}

	// Check expiry
	if time.Now().After(record.ExpiresAt) {
		return errors.New("OTP expired")
	}

	// Compare OTP
	err = bcrypt.CompareHashAndPassword([]byte(record.OTP), []byte(inputOTP))
	if err != nil {
		return errors.New("invalid OTP")
	}

	// Mark verified
	s.OTPRepo.MarkVerified(email)

	return nil
}