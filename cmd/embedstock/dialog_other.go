//go:build !windows

package main

import (
	"context"
	"errors"
	"net/http"
)

func runWindow(context.Context, string, *http.ServeMux) error {
	return errors.New("-window requires Windows")
}

func launchPortable(start func(desktopWindow) error) error { return start(runWindow) }

func askMigration(string, string) (bool, error) { return false, errCancelled }
func showStartupError(error)                    {}
