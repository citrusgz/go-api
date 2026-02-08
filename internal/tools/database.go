package tools

import (
	log "github.com/sirupsen/logrus"
)

// database collections
type LoginDetails struct {
	AuthToken string
	Username  string
}

type CoinDetails struct {
	Coins int64
	Username string
}

type DatabaseInterFace interface {
	GetUserLoginDetails(username string) *LoginDetails
	GetUserCoins(username string) *CoinDetails
	SetupDatabase() error
}

func NewDataBase() (*DatabaseInterFace, error) {
	var database DatabaseInterFace = &mockDB{}

	var err error = database.SetupDatabase()
	if err != nil {
		log.Error("Error setting up database:", err)
		return nil, err
	}

	return &database, nil
}