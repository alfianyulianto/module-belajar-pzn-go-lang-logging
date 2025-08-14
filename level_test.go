package _6_14_pzn_go_lang_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestLevel(t *testing.T) {
	logrus.Trace("Trace")
	logrus.Debug("Debug")
	logrus.Info("Info")
	logrus.Warn("Warn")
	logrus.Error("Error")
	logrus.Fatal("Fatal")
	logrus.Panic("Panic")
}

func TestLoggingLevel(t *testing.T) {
	logrus.SetLevel(logrus.TraceLevel)

	logrus.Trace("Trace")
	logrus.Debug("Debug")
	logrus.Info("Info")
	logrus.Warn("Warn")
	logrus.Error("Error")
	logrus.Fatal("Fatal")
	logrus.Panic("Panic")
}
