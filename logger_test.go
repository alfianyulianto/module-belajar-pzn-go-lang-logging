package _6_14_pzn_go_lang_logging

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"testing"
)

func TestLogger(t *testing.T) {
	logger := logrus.New()

	//INFO: untuk mencetak message kedalam logger
	logger.Println("Hello Logger") // time="2025-08-04T12:46:59+07:00" level=info msg="Hello Logger"
	fmt.Println("Hello World")
}
