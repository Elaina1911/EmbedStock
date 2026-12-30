//go:build !windows

package main

import (
	"context"
	"errors"
)

func runWindow(context.Context, string) error { return errors.New("-window requires Windows") }

func askMigration(string, string) (bool, error) { return false, errCancelled }
func showStartupError(error)                    {}
