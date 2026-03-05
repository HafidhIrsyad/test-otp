package repository

import (
	"fmt"
	"otp-service/config"
	"otp-service/models"

	"gorm.io/gorm"
)

type OtpRepositoryI interface {
	SaveOtp(req models.OTP)(err error)
	ValidateOTP(otp, userId string)(resp models.OTP, err error)
	DeleteOtp(otp models.OTP)(err error)
}

type OtpRepository struct {
	db  *gorm.DB
	cfg *config.OTPConfig
}

func NewOTPRepository(db  *gorm.DB, cfg *config.OTPConfig) OtpRepositoryI {
	return &OtpRepository{db: db, cfg: cfg}
}


func (h *OtpRepository) SaveOtp(req models.OTP)(err error) {
	fmt.Println(req, "di repo")
	err = h.db.Table("otps").Create(&req).Error
	if err != nil {
		return err
	}

	return nil
}

func (h *OtpRepository) ValidateOTP(otp, userId string)(resp models.OTP, err error) {
	query := `select * from otps where code = ? and user_id = ?`

	var otpData models.OTP
	params := []interface{}{}
	params = append(params, otp, userId)
	sql := h.db.Raw(query, params...).Scan(&otpData)
	if sql.Error != nil {
		return resp, sql.Error
	}

	return otpData, nil
}

func (h *OtpRepository) DeleteOtp(otp models.OTP)(err error) {
	err = h.db.Delete(&otp).Error
	if err != nil {
		return err
	}

	return nil
}
