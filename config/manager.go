// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package config

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"reflect"
	"strconv"
	"strings"
	"syscall"
)

// ConfigManager uses the package facilities, there should be at least one
// instance of it. It holds the configuration feeders and structs.
type ConfigManager[C any] struct {
	Config     *C
	ConfigFile string
	Feeders    []Feeder
}

type ConfigManagerOption[C any] func(cm *ConfigManager[C]) error

func WithFeeder[C any](feeder Feeder) ConfigManagerOption[C] {
	return func(cm *ConfigManager[C]) error {
		cm.AddFeeder(feeder)
		return nil
	}
}

func WithFile[C any](file string, forceCreate bool) ConfigManagerOption[C] {
	return func(cm *ConfigManager[C]) error {
		ext := strings.Split(file, ".")
		if len(ext) == 1 {
			return fmt.Errorf("unknown file extension for config file: %s", file)
		}

		_, err := os.Stat(file)

		switch ext[len(ext)-1] {
		case "yaml", "yml":
			yml := YamlFeeder{
				File: file,
			}
			if os.IsNotExist(err) {
				err := yml.Write(cm.Config, forceCreate)
				if err != nil {
					return fmt.Errorf("could not write initial config: %v", err)
				}
			}
			return WithFeeder[C](yml)(cm)
		default:
			return fmt.Errorf("unsupported file extension: %s", file)
		}
	}
}

func WithDefaultConfigFile[C any]() ConfigManagerOption[C] {
	return func(cm *ConfigManager[C]) error {
		return WithFile[C](DefaultConfigFile(), true)(cm)
	}
}

func NewConfigManager[C any](c *C, opts ...ConfigManagerOption[C]) (*ConfigManager[C], error) {
	if c == nil {
		return nil, fmt.Errorf("cannot instantiate ConfigManager without Config")
	}

	cm := &ConfigManager[C]{
		Config: c,
	}

	for _, o := range opts {
		if err := o(cm); err != nil {
			return nil, fmt.Errorf("could not apply config manager option: %v", err)
		}
	}

	// Feed the config, pass the manager anyway if this fails, we still have
	// defaults
	if err := cm.Feed(); err != nil {
		return cm, fmt.Errorf("could not feed config: %v", err)
	}

	return cm, nil
}

// AddFeeder adds a feeder that provides configuration data.
func (cm *ConfigManager[C]) AddFeeder(f Feeder) *ConfigManager[C] {
	if f == nil {
		return cm
	}

	cm.Feeders = append(cm.Feeders, f)
	return cm
}

// Feed binds configuration data from added feeders to the added structs.
func (cm *ConfigManager[C]) Feed() error {
	for _, f := range cm.Feeders {
		if err := cm.feedStruct(f, cm.Config); err != nil {
			return err
		}
	}

	return nil
}

func (cm *ConfigManager[C]) Write(merge bool) error {
	for _, f := range cm.Feeders {
		if err := f.Write(cm.Config, merge); err != nil {
			return err
		}
	}

	return nil
}

// convertType attempts to convert an arbitrary value to a target reflect.Type.
func convertType(value any, targetType reflect.Type) (reflect.Value, error) {
	val := reflect.ValueOf(value)

	if val.Type().AssignableTo(targetType) {
		return val, nil
	}

	switch targetType.Kind() {
	case reflect.String:
		return reflect.ValueOf(fmt.Sprintf("%v", value)), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		switch v := value.(type) {
		case string:
			if intVal, err := strconv.ParseInt(v, 10, 64); err == nil {
				return reflect.ValueOf(intVal).Convert(targetType), nil
			}
		case float64:
			return reflect.ValueOf(int64(v)).Convert(targetType), nil
		case bool:
			if v {
				return reflect.ValueOf(int64(1)).Convert(targetType), nil
			}
			return reflect.ValueOf(int64(0)).Convert(targetType), nil
		}
	case reflect.Float32, reflect.Float64:
		switch v := value.(type) {
		case string:
			if floatVal, err := strconv.ParseFloat(v, 64); err == nil {
				return reflect.ValueOf(floatVal).Convert(targetType), nil
			}
		case int:
			return reflect.ValueOf(float64(v)).Convert(targetType), nil
		case bool:
			if v {
				return reflect.ValueOf(float64(1.0)).Convert(targetType), nil
			}
			return reflect.ValueOf(float64(0.0)).Convert(targetType), nil
		}
	case reflect.Bool:
		switch v := value.(type) {
		case string:
			if b, err := strconv.ParseBool(v); err == nil {
				return reflect.ValueOf(b), nil
			}
		case int, int64:
			return reflect.ValueOf(v != 0), nil
		case float64:
			return reflect.ValueOf(v != 0.0), nil
		}
	}

	return reflect.Value{}, errors.New("unsupported type conversion")
}

// getYAMLTag extracts the YAML tag from a struct field.
func getYAMLTag(field reflect.StructField, ok bool) string {
	if !ok {
		return ""
	}
	tag := field.Tag.Get("yaml")
	if tag == "" {
		return field.Name
	}
	return strings.Split(tag, ",")[0]
}

// Set updates any field in the config struct using a dot-separated key.
func (cm *ConfigManager[C]) Set(key string, val any) error {
	field, keys, i, err := cm.traverse(key, true)
	if err != nil || !field.IsValid() {
		return err
	}

	// Handle map[string]map[string]string fields.
	if field.Kind() == reflect.Map && field.Type().Elem().Kind() == reflect.Map {
		if i+2 != len(keys)-1 {
			return errors.New("invalid nested map key path length: " + keys[i])
		}
		outerKey := keys[i+1]
		innerKey := keys[i+2]

		if field.IsNil() {
			field.Set(reflect.MakeMap(field.Type()))
		}

		innerMap := field.MapIndex(reflect.ValueOf(outerKey))
		if !innerMap.IsValid() || innerMap.IsNil() {
			innerMap = reflect.MakeMap(field.Type().Elem())
		}

		strVal, ok := val.(string)
		if !ok {
			strVal = fmt.Sprintf("%v", val)
		}
		innerMap.SetMapIndex(reflect.ValueOf(innerKey), reflect.ValueOf(strVal))
		field.SetMapIndex(reflect.ValueOf(outerKey), innerMap)
		return nil
	}

	// Handle map[string]string fields: the next key is the map key.
	if field.Kind() == reflect.Map {
		if i+1 != len(keys)-1 {
			return errors.New("cannot traverse further into map: " + keys[i])
		}
		mapKey := keys[i+1]
		if field.IsNil() {
			field.Set(reflect.MakeMap(field.Type()))
		}
		strVal, ok := val.(string)
		if !ok {
			strVal = fmt.Sprintf("%v", val)
		}
		field.SetMapIndex(
			reflect.ValueOf(mapKey),
			reflect.ValueOf(strVal),
		)
		return nil
	}

	if !field.CanSet() {
		return errors.New("cannot set field: " + keys[i])
	}
	convertedVal, err := convertType(val, field.Type())
	if err != nil {
		return err
	}
	field.Set(convertedVal)
	return nil
}

// Unset removes a key from the config. For map fields (e.g. toolchain.CC) it
// deletes the map entry. For scalar fields it resets them to the zero value.
func (cm *ConfigManager[C]) Unset(key string) error {
	field, keys, i, err := cm.traverse(key, false)
	if err != nil || !field.IsValid() {
		return err
	}

	// Handle map[string]map[string]string fields.
	if field.Kind() == reflect.Map && field.Type().Elem().Kind() == reflect.Map {
		if i+2 != len(keys)-1 {
			return errors.New("invalid nested map key path length: " + keys[i])
		}
		outerKey := keys[i+1]
		innerKey := keys[i+2]

		if !field.IsNil() {
			innerMap := field.MapIndex(reflect.ValueOf(outerKey))
			if innerMap.IsValid() && !innerMap.IsNil() {
				innerMap.SetMapIndex(reflect.ValueOf(innerKey), reflect.Value{})
				if innerMap.Len() == 0 {
					field.SetMapIndex(reflect.ValueOf(outerKey), reflect.Value{})
				}
			}
		}
		return nil
	}

	// Handle map[string]string fields.
	if field.Kind() == reflect.Map {
		if i+1 != len(keys)-1 {
			return errors.New("cannot traverse further into map: " + keys[i])
		}
		if !field.IsNil() {
			field.SetMapIndex(reflect.ValueOf(keys[i+1]), reflect.Value{})
		}
		return nil
	}

	if !field.CanSet() {
		return errors.New("cannot unset field: " + keys[i])
	}
	field.Set(reflect.Zero(field.Type()))
	return nil
}

// traverse walks the config struct to find the target field and leaf key(s).
// It returns the reflect.Value of the parent structure/map containing the target,
// the remaining key slice, and the current index inside the keys.
func (cm *ConfigManager[C]) traverse(key string, createIfNil bool) (reflect.Value, []string, int, error) {
	v := reflect.ValueOf(cm.Config)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, nil, 0, errors.New("cfg must be a pointer to a struct")
	}

	v = v.Elem()
	keys := strings.Split(key, ".")

	for i, k := range keys {
		field := v.FieldByNameFunc(func(f string) bool {
			return getYAMLTag(v.Type().FieldByName(f)) == k
		})

		if !field.IsValid() {
			return reflect.Value{}, nil, 0, errors.New("invalid key: " + k)
		}

		// Handle nested map or map fields at the parent level
		isNestedMap := field.Kind() == reflect.Map &&
			field.Type().Key().Kind() == reflect.String &&
			field.Type().Elem().Kind() == reflect.Map
		isSimpleMap := field.Kind() == reflect.Map &&
			field.Type().Key().Kind() == reflect.String &&
			field.Type().Elem().Kind() == reflect.String

		if isNestedMap || isSimpleMap {
			return field, keys, i, nil
		}

		// Handle leaf node
		if i == len(keys)-1 {
			return field, keys, i, nil
		}

		// Traverse pointer
		if field.Kind() == reflect.Ptr {
			if field.IsNil() {
				if !createIfNil {
					return reflect.Value{}, nil, 0, errors.New("cannot traverse nil pointer: " + k)
				}
				field.Set(reflect.New(field.Type().Elem()))
			}
			v = field.Elem()
		} else {
			v = field
		}
	}

	return v, keys, len(keys) - 1, nil
}

// SetupListener adds an OS signal listener to the Config instance. The listener
// listens to the `SIGHUP` signal and refreshes the Config instance. It would
// call the provided fallback if the refresh process failed.
func (cm *ConfigManager[C]) SetupListener(fallback func(err error)) *ConfigManager[C] {
	s := make(chan os.Signal, 1)

	signal.Notify(s, syscall.SIGHUP)

	go func() {
		for {
			<-s
			if err := cm.Feed(); err != nil {
				fallback(err)
			}
		}
	}()

	return cm
}

// feedStruct feeds a struct using given feeder.
func (cm *ConfigManager[C]) feedStruct(f Feeder, s interface{}) error {
	if err := f.Feed(s); err != nil {
		return fmt.Errorf("failed to feed config: %v", err)
	}

	return nil
}

func AllowedValues(key string) []string {
	for _, details := range ConfigDetails() {
		if details.Key == key {
			return details.AllowedValues
		}
	}

	return []string{}
}

// FetchLogLevelFromArgs returns the log level set via the --log-level flag or
// the KRAFTKIT_LOG_LEVEL environment variable. This must be called before
// flags are populated via AttributeFlags so that log messages emitted during
// early config loading respect the user's chosen level.
func FetchLogLevelFromArgs(args []string) (level string) {
	if v := os.Getenv("KRAFTKIT_LOG_LEVEL"); v != "" {
		level = v
	}

	for idx, arg := range args {
		if !strings.HasPrefix(arg, "--log-level") {
			continue
		}
		if strings.Contains(arg, "=") {
			if split := strings.Split(arg, "="); len(split) == 2 {
				level = split[1]
			}
		} else {
			if idx+1 < len(args) && !strings.HasPrefix(args[idx+1], "-") {
				level = args[idx+1]
			}
		}
		break
	}
	return
}

// FetchLogTypeFromArgs returns the log type set via the --log-type flag or
// the KRAFTKIT_LOG_TYPE environment variable. This must be called before
// flags are populated via AttributeFlags so that log messages emitted during
// early config loading use the user's chosen formatter.
func FetchLogTypeFromArgs(args []string) (logType string) {
	if v := os.Getenv("KRAFTKIT_LOG_TYPE"); v != "" {
		logType = v
	}

	for idx, arg := range args {
		if !strings.HasPrefix(arg, "--log-type") {
			continue
		}
		if strings.Contains(arg, "=") {
			if split := strings.Split(arg, "="); len(split) == 2 {
				logType = split[1]
			}
		} else {
			if idx+1 < len(args) && !strings.HasPrefix(args[idx+1], "-") {
				logType = args[idx+1]
			}
		}
		break
	}
	return
}

// FetchConfigDirFromArgs returns the path to the alternate config directory
// that can be set via the --config-dir flag. This needs to be fetched before flags
// are populated with AttributeFlags to ensure that the function is called only once.
func FetchConfigDirFromArgs(args []string) (path string) {
	for idx, arg := range args {
		if !strings.HasPrefix(arg, "--config-dir") {
			continue
		}
		if strings.Contains(arg, "=") {
			if split := strings.Split(arg, "="); len(split) == 2 {
				path = split[1]
			}
		} else {
			if idx+1 < len(args) && !strings.HasPrefix(args[idx+1], "-") {
				path = args[idx+1]
			}
		}
		break
	}
	return
}

func Default[C any](key string) string {
	found, _, def, _, err := findConfigDefault[C](key, "", "", reflect.ValueOf(new([0]C)))
	if err != nil || found != key {
		return def
	}

	return ""
}

func findConfigDefault[C any](needle, offset, def string, v reflect.Value) (string, string, string, reflect.Value, error) {
	if v.Kind() != reflect.Ptr {
		return needle, offset, def, v, fmt.Errorf("not a pointer value")
	}

	if needle == offset {
		return needle, offset, def, v, nil
	}

	v = reflect.Indirect(v)
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Tag.Get("json")
			if len(name) == 0 {
				continue
			}

			check := name
			if len(offset) > 0 {
				check = offset + "." + name
			}

			dNeedle, dOffset, dDef, dv, dErr := findConfigDefault[C](
				needle,
				check,
				v.Type().Field(i).Tag.Get("default"),
				v.Field(i).Addr(),
			)

			if dOffset == needle {
				return dNeedle, dOffset, dDef, dv, dErr
			}
		}
	}

	return needle, offset, def, v, fmt.Errorf("could not find default for: %s", needle)
}
