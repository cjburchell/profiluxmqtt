package mqtt

import (
	"errors"
	"testing"
	"time"

	"github.com/cjburchell/profiluxmqtt/data/repo"
	"github.com/cjburchell/profiluxmqtt/models"
	logger "github.com/cjburchell/uatu-go"
	paho "github.com/eclipse/paho.mqtt.golang"
)

type testPublishToken struct {
	paho.Token
	done chan struct{}
	err  error
}

func (token *testPublishToken) Wait() bool {
	<-token.done
	return true
}

func (token *testPublishToken) Error() error { return token.err }

type testPublication struct {
	topic   string
	payload string
	retain  bool
	token   *testPublishToken
}

type testPublisher struct {
	paho.Client
	messages []testPublication
}

func (client *testPublisher) Publish(topic string, _ byte, retain bool, payload interface{}) paho.Token {
	token := &testPublishToken{done: make(chan struct{})}
	client.messages = append(client.messages, testPublication{topic, payload.(string), retain, token})
	return token
}

func finishPublish(t *testing.T, bridge *ProfiluxMqtt, message testPublication, err error) {
	t.Helper()
	message.token.err = err
	close(message.token.done)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		bridge.mutex.Lock()
		pending := bridge.pending[message.topic]
		bridge.mutex.Unlock()
		if pending == nil {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("publish result for %s was not processed", message.topic)
}

func TestAlarmPublishRetriesAfterFailure(t *testing.T) {
	var bridge ProfiluxMqtt
	client := &testPublisher{}
	log := logger.Create(logger.Settings{})
	const topic = "device/Controller/alarm"

	bridge.PublishMQTT(client, log, topic, "OFF", false)
	finishPublish(t, &bridge, client.messages[0], errors.New("broker unavailable"))

	bridge.PublishMQTT(client, log, topic, "OFF", false)
	if len(client.messages) != 2 {
		t.Fatalf("got %d publishes, want an initial publish and a retry", len(client.messages))
	}
	finishPublish(t, &bridge, client.messages[1], nil)

	bridge.PublishMQTT(client, log, topic, "OFF", false)
	if len(client.messages) != 2 {
		t.Fatal("acknowledged state was published again")
	}
}

func TestRemoveMissingLevelAlarm(t *testing.T) {
	var bridge ProfiluxMqtt
	client := &testPublisher{}
	log := logger.Create(logger.Settings{})
	controller := repo.NewController()
	active := models.NewLevelSensor(0)
	if err := controller.SetLevelSensor(active); err != nil {
		t.Fatal(err)
	}

	bridge.removeMissingAlarms(client, log, "device", models.LevelSensorType, "Level", 2, func(id string) error {
		_, err := controller.GetLevelSensor(id)
		return err
	})

	id := models.GetID(models.LevelSensorType, 1)
	wantTopics := []string{
		"homeassistant/binary_sensor/device/" + id + "_Alarm/config",
		"profiluxmqtt/device/Level/" + id + "/alarm",
	}
	if len(client.messages) != len(wantTopics) {
		t.Fatalf("got %d publishes, want %d", len(client.messages), len(wantTopics))
	}
	for index, message := range client.messages {
		if message.topic != wantTopics[index] || message.payload != "" || !message.retain {
			t.Errorf("expected retained deletion for %s, got %+v", wantTopics[index], message)
		}
		finishPublish(t, &bridge, message, nil)
	}
}
