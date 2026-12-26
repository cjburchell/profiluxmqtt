package mqtt

import (
	"fmt"
	"github.com/cjburchell/profiluxmqtt/commands"
	data "github.com/cjburchell/profiluxmqtt/data/repo"
	appSettings "github.com/cjburchell/profiluxmqtt/settings"
	logger "github.com/cjburchell/uatu-go"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"strconv"
	"strings"
	"time"
)

func RegisterCommands(commandRefresh chan string, mqttClient mqtt.Client, controllerRepo data.Controller, log logger.ILog, appConfig appSettings.Config) error {
	token := mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/Maintenance/+/command": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		tokens := strings.Split(message.Topic(), "/")
		index, err := parseTopicIndex(tokens, 3)
		if err != nil {
			log.Errorf(err, "Invalid maintenance command topic %s", message.Topic())
			return
		}
		log.Printf("Maintenance: %d", index)
		commands.Maintenance(index, string(message.Payload()) == "ON", controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	if err := waitForSubscribe(token, log); err != nil {
		return err
	}

	token = mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/Reminders/+/reset": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		tokens := strings.Split(message.Topic(), "/")
		index, err := parseTopicIndex(tokens, 3)
		if err != nil {
			log.Errorf(err, "Invalid reminder reset topic %s", message.Topic())
			return
		}
		log.Printf("Reset Reminders: %d", index)
		commands.ResetReminder(index, controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	if err := waitForSubscribe(token, log); err != nil {
		return err
	}

	token = mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/Level/+/clearalarm": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		tokens := strings.Split(message.Topic(), "/")
		if len(tokens) <= 3 {
			log.Warnf("Invalid clear alarm topic %s", message.Topic())
			return
		}
		log.Printf("Clear Alarm: %s", tokens[3])
		commands.ClearLevelAlarm(tokens[3], controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	if err := waitForSubscribe(token, log); err != nil {
		return err
	}

	token = mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/Level/+/startwaterchange": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		tokens := strings.Split(message.Topic(), "/")
		if len(tokens) <= 3 {
			log.Warnf("Invalid water change topic %s", message.Topic())
			return
		}
		log.Printf("Water Change: %s", tokens[3])
		commands.WaterChange(tokens[3], controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	if err := waitForSubscribe(token, log); err != nil {
		return err
	}

	token = mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/Controller/feedpause": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		log.Printf("Start Feed Pause")
		commands.FeedPause(true, controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	if err := waitForSubscribe(token, log); err != nil {
		return err
	}

	token = mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/Controller/ManualSockets/command": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		log.Printf("Manual Sockets")
		commands.ManualSockets(string(message.Payload()) == "ON", controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	if err := waitForSubscribe(token, log); err != nil {
		return err
	}

	token = mqttClient.SubscribeMultiple(map[string]byte{
		"profiluxmqtt/+/SPorts/+/command": 1}, func(_ mqtt.Client, message mqtt.Message) {
		if message.Retained() {
			log.Warnf("Ignoring retained command topic=%s", message.Topic())
			return
		}
		log.Printf("Received command topic=%s", message.Topic())
		tokens := strings.Split(message.Topic(), "/")
		if len(tokens) <= 3 {
			log.Warnf("Invalid socket command topic %s", message.Topic())
			return
		}
		log.Printf("SPort: %s", tokens[3])
		commands.ManualSockets(true, controllerRepo, log, appConfig.Connection)
		commands.SetSocketState(tokens[3], string(message.Payload()) == "ON", controllerRepo, log, appConfig.Connection)
		requestRefresh(commandRefresh)
	})
	return waitForSubscribe(token, log)
}

func waitForSubscribe(token mqtt.Token, log logger.ILog) error {
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("subscription acknowledgement timed out")
	}
	if err := token.Error(); err != nil {
		return err
	}
	if result, ok := token.(interface{ Result() map[string]byte }); ok {
		for topic, qos := range result.Result() {
			if qos > 2 {
				return fmt.Errorf("subscription rejected: topic=%s qos=%d", topic, qos)
			}
			log.Printf("Subscription registered topic=%s qos=%d", topic, qos)
		}
	}
	return nil
}

// RestoreSubscriptions serializes registration and retries failed subscriptions.
// A buffered notification preserves reconnects occurring during registration.
func RestoreSubscriptions(client mqtt.Client, log logger.ILog, connected <-chan struct{}, register func() error) {
	for range connected {
		for client.IsConnectionOpen() {
			if err := register(); err != nil {
				log.Errorf(err, "MQTT subscription registration failed; retrying")
				time.Sleep(time.Second)
				continue
			}
			log.Print("MQTT subscription registration complete")
			break
		}
	}
}
func parseTopicIndex(tokens []string, index int) (int, error) {
	if len(tokens) <= index {
		return 0, fmt.Errorf("topic has %d segments, expected at least %d", len(tokens), index+1)
	}

	value, err := strconv.Atoi(tokens[index])
	if err != nil {
		return 0, err
	}

	return value, nil
}

func requestRefresh(commandRefresh chan string) {
	select {
	case commandRefresh <- "Update":
	default:
	}
}
