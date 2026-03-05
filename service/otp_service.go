package service

import (
	"errors"
	"fmt"
	"math/rand"
	"otp-service/models"
	"otp-service/repository"
	"time"

	"github.com/google/uuid"
)

type OtpServiceI interface {
	SaveOtpService(userId string)(otpCode string, err error)
	ValidateOTP(input models.OtpInput)(err error)
}


type OtpService struct {
	repoOtp repository.OtpRepositoryI
}

func NewOTPHandler(repoOtp repository.OtpRepositoryI) OtpServiceI {
	return &OtpService{repoOtp: repoOtp}
}


func (o *OtpService) SaveOtpService(userId string)(otpCode string, err error){
	fmt.Println(userId, "test123")
	code := generateOTP(6)
	expiresAt := time.Now().Add(time.Duration(5) * time.Minute)

	otp := models.OTP{
		ID:        uuid.New(),
		UserId:     userId,
		Code:      code,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}

	err = o.repoOtp.SaveOtp(otp)
	if err != nil {
		return "", err
	}

	return code, nil
}

func (o *OtpService) ValidateOTP(input models.OtpInput)(err error){
	resp, err := o.repoOtp.ValidateOTP(input.Otp, input.UserId)
	if err != nil {
		return err
	}

	if resp.Code == "" {
		return errors.New("OTP not found")
	}

	if time.Now().After(resp.ExpiresAt) {
		return errors.New("OTP has expired")
	}

	err = o.repoOtp.DeleteOtp(resp)
	if err != nil {
		return err
	}

	return nil
}

func generateOTP(length int) string {
	const digits = "0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = digits[rand.Intn(len(digits))]
	}
	return string(b)
}
