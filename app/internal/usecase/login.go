package usecase

import (
	"database/sql"
	"errors"
	"strings"

	"app/internal/entity"
	"app/internal/utils"
)

// Login handles user login business logic
func (u usecase) Login(req entity.LoginRequest) (*entity.AuthResponse, error) {
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.Password == "" {
		return nil, errors.New("email and password are required")
	}

	user, err := u.userRepo.GetByEmail(req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUnauthorized
		}
		return nil, err
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, ErrUnauthorized
	}

	token, err := utils.GenerateJWT(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	resp := &entity.AuthResponse{}
	resp.Token = token
	resp.User.ID = user.ID
	resp.User.Name = user.Name
	resp.User.Email = user.Email

	return resp, nil
}
