package _6_14_pzn_go_lang_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestField(t *testing.T) {
	logger := logrus.New()

	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.WithField("username", "alfian").Info("Hello Alfian")

	logger.WithField("username", "alfa").
		WithField("name", "Alfa").
		Info("Hello Alfa")

}

func TestFields(t *testing.T) {
	logrus.SetFormatter(&logrus.JSONFormatter{})

	//INFO: parameter WithFields itu beritipe Fields yang meripakan alias dari map[string]interface{}
	logrus.WithFields(
		logrus.Fields{
			"username": "alfian",
			"name":     "Alfian Yulianto",
		},
	).Info("Hello Alfian")

}
