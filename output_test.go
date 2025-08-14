package _6_14_pzn_go_lang_logging

import (
	"github.com/sirupsen/logrus"
	"os"
	"testing"
)

func TestOutput(t *testing.T) {
	logger := logrus.New()

	file, _ := os.OpenFile("application.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)

	// INFO: mengganti output ke sebuah file
	logger.SetOutput(file)

	logger.Info("This is Info")
	logger.Warn("This is Warn")
}
