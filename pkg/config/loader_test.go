package config

import (
	"testing"
)

func TestCreateConfig(t *testing.T) {
	if err := CreateDefaultCfg("cfg_test.yaml"); err != nil {
		t.Log(err)
	}
}

func TestLoadConfig(t *testing.T) {
	if cfg, err := LoadCfg("cfg_test.yaml"); err != nil {
		t.Log(err)
	} else {
		t.Log(cfg)
	}
}
