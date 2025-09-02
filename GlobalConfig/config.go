package globalconfig

import (
	"flag"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

type Config struct {
	Verbose    bool   `flag:"verbose" default:"false" usage:"Enable verbose output"`
	Action     string `required:"true" valid:"format,configure" flag:"action" usage:"Action to perform"`
	Partition  string `flag:"partition" usage:"specify which partition we want to change, used with configure action"`
	ConfigFile string `flag:"config" usage:"Config file for either action"`
	InFile     string `flag:"infile" usage:"Input file path"`
	OutFile    string `flag:"outfile" usage:"Output file path"`
}

var globalState *Config
var lock = &sync.Mutex{}

func GetGlobalState() *Config {
	if globalState == nil {
		lock.Lock()
		defer lock.Unlock()
		if globalState == nil {
			globalState = &Config{}
		}
	}
	return globalState
}

func (c *Config) BindFlags() error {
	v := reflect.ValueOf(c).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		flagName := field.Tag.Get("flag")
		if flagName == "" {
			continue // Skip fields without flag tag
		}

		usage := field.Tag.Get("usage")
		defaultVal := field.Tag.Get("default")

		switch field.Type.Kind() {
		case reflect.String:
			flag.StringVar(fieldValue.Addr().Interface().(*string), flagName, defaultVal, usage)
		case reflect.Bool:
			defaultBool, _ := strconv.ParseBool(defaultVal)
			flag.BoolVar(fieldValue.Addr().Interface().(*bool), flagName, defaultBool, usage)
		case reflect.Int:
			defaultInt, _ := strconv.Atoi(defaultVal)
			flag.IntVar(fieldValue.Addr().Interface().(*int), flagName, defaultInt, usage)
		}
	}

	return nil
}

func (c *Config) Validate() error {
	v := reflect.ValueOf(c).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// Check required fields
		if field.Tag.Get("required") == "true" {
			if field.Type.Kind() == reflect.String && fieldValue.String() == "" {
				return fmt.Errorf("field %s is required", field.Tag.Get("flag"))
			}
		}

		// Validate against allowed values
		if validValues := field.Tag.Get("valid"); validValues != "" && field.Type.Kind() == reflect.String {
			value := fieldValue.String()
			if value != "" {
				valid := false
				for _, validValue := range strings.Split(validValues, ",") {
					if strings.TrimSpace(validValue) == value {
						valid = true
						break
					}
				}
				if !valid {
					return fmt.Errorf("field %s has invalid value '%s', valid values: %s",
						field.Tag.Get("flag"), value, validValues)
				}
			}
		}
	}

	return nil
}
