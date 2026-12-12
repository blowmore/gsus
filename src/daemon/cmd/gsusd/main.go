package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

const (
	serviceName   = "org.gsus"
	objectPath    = dbus.ObjectPath("/org/gsus")
	interfaceName = "org.gsus"
)

var (
	version            = "development"
	dbusContractBase64 string
)

type api struct{}

func (api) Ping() (string, *dbus.Error) {
	log.Printf("received D-Bus method %s.Ping", interfaceName)
	log.Printf("replying to D-Bus method %s.Ping with pong", interfaceName)
	return "pong", nil
}

func run(ctx context.Context) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect to the D-Bus session bus: %w", err)
	}
	defer conn.Close()

	dbusContract, err := base64.StdEncoding.DecodeString(dbusContractBase64)
	if err != nil {
		return fmt.Errorf("decode the D-Bus contract: %w", err)
	}
	if err := conn.Export(api{}, objectPath, interfaceName); err != nil {
		return fmt.Errorf("export %s at %s: %w", interfaceName, objectPath, err)
	}
	if err := conn.Export(introspect.Introspectable(string(dbusContract)), objectPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return fmt.Errorf("export D-Bus introspection at %s: %w", objectPath, err)
	}

	reply, err := conn.RequestName(serviceName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fmt.Errorf("request D-Bus name %s: %w", serviceName, err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner && reply != dbus.RequestNameReplyAlreadyOwner {
		return fmt.Errorf("D-Bus name %s is already owned", serviceName)
	}

	log.Printf("gsusd %s is ready", version)
	select {
	case <-ctx.Done():
		log.Print("shutdown requested")
		return nil
	case <-conn.Context().Done():
		return errors.New("D-Bus session connection closed")
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Printf("gsusd: %v", err)
		os.Exit(1)
	}
}
