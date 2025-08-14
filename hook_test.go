package _6_14_pzn_go_lang_logging

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"testing"
)

type SampleHook struct {
}

func (s *SampleHook) Levels() []logrus.Level {

	return []logrus.Level{logrus.ErrorLevel, logrus.WarnLevel}
}

// INFO: Fire digunakan untuk mengrim ketika ada error level yang ada di method Levels()
// INFO: jika kita ingin menrimkan ke sebua tellegram atau email atau yang lain bisa kita definisikan di Fire
func (s *SampleHook) Fire(entry *logrus.Entry) error {
	fmt.Println("Sampel Hook", entry.Level, entry.Message)
	return nil
}

func TestHook(t *testing.T) {
	logrus.AddHook(&SampleHook{})

	logrus.Warn("Hello World")
}
