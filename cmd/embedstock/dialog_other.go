//go:build !windows

package main

func askMigration(string, string) (bool, error) { return false, errCancelled }
func showStartupError(error)                    {}
