package _6_14_pzn_go_lang_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestEntry(t *testing.T) {
	logger := logrus.New()
	logger.Formatter = &logrus.JSONFormatter{}

	entry := logrus.NewEntry(logger)
	entry.WithField("username", "alfian").
		Info("Hello World")
}
