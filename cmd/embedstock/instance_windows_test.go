package main

import (
	"context"
	"errors"
	"net/http"
	"runtime"
	"testing"

	"golang.org/x/sys/windows"
)

func TestDesktopUsesCallingThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	caller := windows.GetCurrentThreadId()
	err := serve(t.TempDir(), "0", "", false, nil, func(context.Context, string, *http.ServeMux) error {
		if windows.GetCurrentThreadId() != caller {
			return errors.New("desktop moved off the COM startup thread")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPortableIdentity(t *testing.T) {
	id := instanceClass(`C:\器件 库\EmbedStock.exe`)
	if id != instanceClass(`c:\器件 库\.\EMBEDstock.EXE`) {
		t.Fatal("path case or spelling changed the desktop identity")
	}
	if id == instanceClass(`C:\另一份库存\EmbedStock.exe`) || id == instanceClass(`C:\器件 库\other.exe`) {
		t.Fatal("distinct portable executables must not share a desktop identity")
	}
}

func TestPortableLaunchBeforeWindowExists(t *testing.T) {
	// A launch during startup must not attempt a second bind or migration.
	failure := errors.New("first launch failed")
	err := launchPortable(func(desktopWindow) error {
		if err := launchPortable(func(desktopWindow) error {
			t.Error("duplicate launch reached startup")
			return nil
		}); err != nil {
			t.Error(err)
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("startup error lost: %v", err)
	}
	started := false
	if err := launchPortable(func(desktopWindow) error {
		started = true
		return nil
	}); err != nil || !started {
		t.Fatal("failed startup blocked next launch", err)
	}
}
