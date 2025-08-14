package _6_14_pzn_go_lang_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestFormatter(t *testing.T) {
	logger := logrus.New()

	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.Info("This is Info")
	logger.Warn("This is Warn")
	logger.Error("This is Error")
}
