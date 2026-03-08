package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	MQTTBroker     string
	MQTTTopic      string
	PiholeURL      string
	PiholePassword string
	PiholeGroup    string
	PressWindowMS  int
	WebAddr        string
}

func Load() (*Config, error) {
	cfg := &Config{
		PiholeGroup:   getEnvDefault("PIHOLE_GROUP", "killswitch"),
		PressWindowMS: 3000,
		WebAddr:       getEnvDefault("WEB_ADDR", ":8080"),
	}

	var missing []string
	for _, pair := range []struct {
		field *string
		key   string
	}{
		{&cfg.MQTTBroker, "MQTT_BROKER"},
		{&cfg.MQTTTopic, "MQTT_TOPIC"},
		{&cfg.PiholeURL, "PIHOLE_URL"},
		{&cfg.PiholePassword, "PIHOLE_PASSWORD"},
	} {
		*pair.field = os.Getenv(pair.key)
		if *pair.field == "" {
			missing = append(missing, pair.key)
		}
	}

	if ms := os.Getenv("PRESS_WINDOW_MS"); ms != "" {
		v, err := strconv.Atoi(ms)
		if err != nil {
			return nil, fmt.Errorf("PRESS_WINDOW_MS must be an integer: %w", err)
		}
		cfg.PressWindowMS = v
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %v", missing)
	}
	return cfg, nil
}

func getEnvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
