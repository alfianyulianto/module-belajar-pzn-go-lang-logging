package _6_14_pzn_go_lang_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestSingleton(t *testing.T) {

	// INFO: ada singleton objcet tanpa kita membuat sebuah object menggunakan New()
	logrus.Info("Hello Info")

	logrus.Error("Hello Error")

	logrus.SetFormatter(&logrus.JSONFormatter{})

	logrus.Warn("Hello Warn")

}
