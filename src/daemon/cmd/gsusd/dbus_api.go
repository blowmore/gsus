package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/godbus/dbus/v5"
)

type api struct {
	auth  *authManager
	drive *driveManager
}

func (service *api) Ping() (string, *dbus.Error) {
	log.Printf("received D-Bus method %s.Ping", interfaceName)
	log.Printf("replying to D-Bus method %s.Ping with pong", interfaceName)
	return "pong", nil
}

func (service *api) GetStatus() (string, string, *dbus.Error) {
	status, message := service.auth.Status()
	return status, message, nil
}

func (service *api) BeginLogin() (string, *dbus.Error) {
	log.Printf("received D-Bus method %s.BeginLogin", interfaceName)
	url, err := service.auth.BeginLogin()
	if err != nil {
		return "", dbus.NewError("org.gsus.Error.Authentication", []interface{}{err.Error()})
	}
	return url, nil
}

func (service *api) CancelLogin() *dbus.Error {
	service.auth.CancelLogin()
	return nil
}

func (service *api) Logout() *dbus.Error {
	log.Printf("received D-Bus method %s.Logout", interfaceName)
	if err := service.auth.Logout(context.Background()); err != nil {
		return dbus.NewError("org.gsus.Error.Authentication", []interface{}{err.Error()})
	}
	return nil
}

func (service *api) ListRootFiles() ([]string, *dbus.Error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	files, err := service.drive.ListRootFiles(ctx)
	if err != nil {
		if errors.Is(err, errUnauthenticated) {
			return nil, dbus.NewError("org.gsus.Error.NotAuthenticated", []interface{}{err.Error()})
		}
		return nil, dbus.NewError("org.gsus.Error.DriveRequest", []interface{}{err.Error()})
	}
	return files, nil
}
