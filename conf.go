package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type MTIConfig struct {
	TimeBeforeAnswer int
	FieldOverrides   map[string]string
	ReturnedFields   []string
}

type Config struct {
	specPath   string `yaml:"spec-path"`
	lengthType string
	MTIs       map[string]*MTIConfig `yaml:",inline"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	cfg := &Config{MTIs: make(map[string]*MTIConfig)}

	if specFile, ok := raw["spec-path"].(string); ok {
		cfg.specPath = specFile
		delete(raw, "spec-path")
	}

	for key, value := range raw {
		if !strings.HasPrefix(key, "mti-") {
			continue
		}
		mti := strings.TrimPrefix(key, "mti-")
		mtiMap, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid config for %s", key)
		}

		mtiCfg := &MTIConfig{FieldOverrides: make(map[string]string)}
		for k, v := range mtiMap {
			if k == "time-before-answer" {
				if t, ok := v.(int); ok {
					mtiCfg.TimeBeforeAnswer = t
				} else {
					return nil, fmt.Errorf("time-before-answer must be int for %s", key)
				}
			} else if strings.HasPrefix(k, "field-number-") {
				fieldNumStr := strings.TrimPrefix(k, "field-number-")
				//fieldNum, err := strconv.Atoi(fieldNumStr)
				if err != nil {
					return nil, fmt.Errorf("invalid field number %s for %s", fieldNumStr, key)
				}
				if val, ok := v.(string); ok {
					mtiCfg.FieldOverrides[fieldNumStr] = val
				} else {
					return nil, fmt.Errorf("field value must be string for %s", key)
				}
			} else if k == "returned-fields" {
				if list, ok := v.([]interface{}); ok {
					for _, item := range list {
						if str, ok := item.(string); ok {
							mtiCfg.ReturnedFields = append(mtiCfg.ReturnedFields, str)
						}
					}
				}
			}
		}
		cfg.MTIs[mti] = mtiCfg
	}
	return cfg, nil
}
