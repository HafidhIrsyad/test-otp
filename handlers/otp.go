package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"otp-service/models"
	"otp-service/service"
)

type OTPHandler struct {
	otpSvc service.OtpServiceI
}

func NewOTPHandler(otpSvc service.OtpServiceI) *OTPHandler {
	return &OTPHandler{otpSvc: otpSvc}
}

func (h *OTPHandler) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var input models.OtpRequest
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, `{"error": "body wrong format"}`, http.StatusBadRequest)
		return
	}

	fmt.Println(input)

	// if input.UserId == "" {
	// 	http.Error(w, `{"error": "user_id is required"}`, http.StatusBadRequest)
	// 	return
	// }

	userId := &input.UserId

	resp, err := h.otpSvc.SaveOtpService(*userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"user_id": "` + input.UserId + `", "otp": "` + resp + `"}`))
}

func (h *OTPHandler) ValidateOTP(w http.ResponseWriter, r *http.Request) {
	var input models.OtpInput
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, `{"error": "req is required"}`, http.StatusBadRequest)
		return
	}

	if input.Otp == "" || input.UserId == "" {
		http.Error(w, `{"error": "otp or user_id is required"}`, http.StatusBadRequest)
		return
	}

	err = h.otpSvc.ValidateOTP(input)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"valid": true, "message": "OTP validated successfully"}`))
}
