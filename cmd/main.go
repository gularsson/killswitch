package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/gularsson/killswitch/internal/config"
	"github.com/gularsson/killswitch/internal/killswitch"
	"github.com/gularsson/killswitch/internal/pihole"
	"github.com/gularsson/killswitch/internal/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	piholeClient := pihole.New(cfg.PiholeURL, cfg.PiholePassword, cfg.PiholeGroup)
	pressWindow := time.Duration(cfg.PressWindowMS) * time.Millisecond
	svc := killswitch.New(piholeClient, pressWindow)

	// Start web UI.
	go func() {
		handler := web.NewHandler(svc)
		log.Printf("web UI listening on %s", cfg.WebAddr)
		if err := http.ListenAndServe(cfg.WebAddr, handler); err != nil {
			log.Fatalf("web server: %v", err)
		}
	}()

	// Start MQTT subscriber.
	mqttOpts := mqtt.NewClientOptions().
		AddBroker(cfg.MQTTBroker).
		SetClientID("killswitch").
		SetAutoReconnect(true).
		SetOnConnectHandler(func(c mqtt.Client) {
			log.Printf("MQTT connected, subscribing to %s", cfg.MQTTTopic)
			if token := c.Subscribe(cfg.MQTTTopic, 1, makeHandler(svc)); token.Wait() && token.Error() != nil {
				log.Fatalf("MQTT subscribe: %v", token.Error())
			}
		})

	client := mqtt.NewClient(mqttOpts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT connect: %v", token.Error())
	}
	defer client.Disconnect(250)

	log.Println("killswitch running")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down")
}

type switchPayload struct {
	Action string `json:"action"`
}

func makeHandler(svc *killswitch.Service) mqtt.MessageHandler {
	return func(_ mqtt.Client, msg mqtt.Message) {
		var p switchPayload
		if err := json.Unmarshal(msg.Payload(), &p); err != nil {
			log.Printf("MQTT parse error: %v", err)
			return
		}
		log.Printf("MQTT action: %q", p.Action)
		switch p.Action {
		case "on":
			svc.OnPress()
		case "off":
			svc.OnOff()
		}
	}
}
