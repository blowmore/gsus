package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

const (
	tokenKeyringService = "org.gsus"
	tokenKeyringAccount = "google-drive-oauth"
)

var errNoStoredToken = errors.New("no Google Drive authorization is stored")

type tokenStore interface {
	Load() (*oauth2.Token, error)
	Save(*oauth2.Token) error
	Delete() error
}

type secretServiceTokenStore struct{}

func (secretServiceTokenStore) Load() (*oauth2.Token, error) {
	encoded, err := keyring.Get(tokenKeyringService, tokenKeyringAccount)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, errNoStoredToken
	}
	if err != nil {
		return nil, fmt.Errorf("read the Google token from Secret Service: %w", err)
	}

	var token oauth2.Token
	if err := json.Unmarshal([]byte(encoded), &token); err != nil {
		return nil, fmt.Errorf("decode the stored Google token: %w", err)
	}
	if token.RefreshToken == "" {
		return nil, errors.New("the stored Google authorization has no refresh token")
	}
	return &token, nil
}

func (secretServiceTokenStore) Save(token *oauth2.Token) error {
	encoded, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("encode the Google token: %w", err)
	}
	if err := keyring.Set(tokenKeyringService, tokenKeyringAccount, string(encoded)); err != nil {
		return fmt.Errorf("store the Google token in Secret Service: %w", err)
	}
	return nil
}

func (secretServiceTokenStore) Delete() error {
	if err := keyring.Delete(tokenKeyringService, tokenKeyringAccount); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("remove the Google token from Secret Service: %w", err)
	}
	return nil
}
