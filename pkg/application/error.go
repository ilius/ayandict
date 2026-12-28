package application

import (
	"log"
	"os"
	"sync"

	qt "github.com/mappu/miqt/qt6"
)

var stdLogger = log.New(
	os.Stderr, // out
	"",        // prefix
	log.LstdFlags,
)

var (
	errorMu       sync.Mutex
	errorQueue    []string
	errorReceiver *qt.QObject
	errDialog     *qt.QErrorMessage
)

func initErrorHandling() {
	errorMu.Lock()
	defer errorMu.Unlock()

	receiver := qt.NewQObject()
	receiver.OnCustomEvent(func(super func(*qt.QEvent), event *qt.QEvent) {
		super(event)
		drainAndShowErrors()
	})
	errorReceiver = receiver

	drainAndShowErrorsLocked()
}

func cleanupErrorHandling() {
	errorMu.Lock()
	defer errorMu.Unlock()

	errorReceiver = nil
	if errDialog != nil {
		errDialog.DeleteLater()
		errDialog = nil
	}
}

func drainAndShowErrors() {
	errorMu.Lock()
	defer errorMu.Unlock()
	drainAndShowErrorsLocked()
}

func drainAndShowErrorsLocked() {
	msgs := errorQueue
	errorQueue = nil

	for _, msg := range msgs {
		displayErrorMessage(msg)
	}
}

func displayErrorMessage(msg string) {
	defer func() {
		if r := recover(); r != nil {
			stdLogger.Printf("Panic in displayErrorMessage: %v", r)
		}
	}()
	if errDialog == nil {
		errDialog = qt.NewQErrorMessage(nil)
	}
	errDialog.ShowMessage(msg)
}

func showErrorMessage(msg string) {
	errorMu.Lock()
	errorQueue = append(errorQueue, msg)
	receiver := errorReceiver
	errorMu.Unlock()

	if receiver != nil {
		qt.QCoreApplication_PostEvent(receiver, qt.NewQEvent(qt.QEvent__User))
	}
}
