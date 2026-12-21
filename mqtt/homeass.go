package mqtt

import (
	"encoding/json"
	"fmt"
	"github.com/cjburchell/profiluxmqtt/data/repo"
	"github.com/cjburchell/profiluxmqtt/models"
	"github.com/cjburchell/profiluxmqtt/profilux/types"
	logger "github.com/cjburchell/uatu-go"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"strings"
)

func (profiMqtt *ProfiluxMqtt) publishHA(mqttClient mqtt.Client, log logger.ILog, platform string, device string, topic string, payload []byte, forceUpdate bool) {
	fullTopic := fmt.Sprintf("homeassistant/%s/%s/%s/config", platform, device, topic)
	profiMqtt.publish(mqttClient, log, fullTopic, string(payload), false, forceUpdate)
}

func RegisterHomeAssistantStatus(mqttClient mqtt.Client, log logger.ILog, republish func()) error {
	token := mqttClient.Subscribe(HomeAssistantStatusTopic, 1, func(_ mqtt.Client, message mqtt.Message) {
		if strings.EqualFold(string(message.Payload()), "online") {
			log.Print("Home Assistant online; republishing discovery")
			go republish()
		}
	})

	if token.Wait() && token.Error() != nil {
		return token.Error()
	}

	return nil
}

type Device struct {
	Identifiers  string `json:"identifiers"`
	Name         string `json:"name"`
	Model        string `json:"model"`
	Manufacturer string `json:"manufacturer"`
	Version      string `json:"hw_version"`
}

type HaBaseConfig struct {
	Device              Device `json:"device"`
	Name                string `json:"name"`
	UniqueId            string `json:"unique_id"`
	AvailabilityTopic   string `json:"availability_topic,omitempty"`
	DeviceClass         string `json:"device_class,omitempty"`
	PayloadAvailable    string `json:"payload_available"`
	PayloadNotAvailable string `json:"payload_not_available"`
	Icon                string `json:"icon,omitempty"`
	IconTemplate        string `json:"icon_template,omitempty"`
}

type HaStateConfig struct {
	HaBaseConfig
	StateTopic        string `json:"state_topic"`
	UnitOfMeasurement string `json:"unit_of_measurement,omitempty"`
}

type HaButtonConfig struct {
	HaBaseConfig
	CommandTopic string `json:"command_topic"`
	StateTopic   string `json:"state_topic"`
}

type HaSwitchConfig struct {
	HaBaseConfig
	StateTopic   string `json:"state_topic"`
	CommandTopic string `json:"command_topic"`
}

func contains(s []types.PortMode, e types.DeviceMode) bool {
	for _, a := range s {
		if a.DeviceMode == e {
			return true
		}
	}
	return false
}

func GetSensorMode(mode types.PortMode, controllerRepo repo.Controller) (class string, icon string) {
	class = ""
	icon = ""
	switch mode.DeviceMode {
	case types.DeviceModeLights:
		class = "light"
	case types.DeviceModeTimer:
		icon = "mdi:clock"
	case types.DeviceModeDecrease:
		if mode.IsProbe {
			probe, err := controllerRepo.GetProbe(models.GetID(models.ProbeType, mode.Port-1))
			if err == nil {
				switch probe.SensorType {
				case types.SensorTypeTemperature:
					class = "cold"
					icon = "mdi:snowflake"
				case types.SensorTypeAirTemperature:
					class = "cold"
					icon = "mdi:snowflake"
				}
			}
		}
	case types.DeviceModeIncrease:
		if mode.IsProbe {
			probe, err := controllerRepo.GetProbe(models.GetID(models.ProbeType, mode.Port-1))
			if err == nil {
				switch probe.SensorType {
				case types.SensorTypeTemperature:
					class = "heat"
					icon = "mdi:fire"
				case types.SensorTypeAirTemperature:
					class = "heat"
					icon = "mdi:fire"
				}
			}
		}
	case types.DeviceModeSubstrate:
		if mode.IsProbe {
			probe, err := controllerRepo.GetProbe(models.GetID(models.ProbeType, mode.Port-1))
			if err == nil {
				switch probe.SensorType {
				case types.SensorTypeTemperature:
					class = "heat"
					icon = "mdi:fire"
				case types.SensorTypeAirTemperature:
					class = "heat"
					icon = "mdi:fire"
				}
			}
		}
	case types.DeviceModeWater:
	case types.DeviceModeCurrentPump:
		icon = "mdi:waves"
	case types.DeviceModeDrainWater:
		icon = "mdi:water-pump"
	case types.DeviceModeProgrammableLogic:
		icon = "mdi:gate-or"
	case types.DeviceModeVariableIllumination:
		class = "light"
	case types.DeviceModeTempPTC:
	case types.DeviceModeDigitalInput:
		icon = "mdi:numeric-10-box-multiple-outline"
	case types.DeviceModeMaintenance:
		icon = "mdi:wrench"
	case types.DeviceModeThunderStorm:
		icon = "mdi:weather-lightning"
	case types.DeviceModeWaterChange:
		icon = "mdi:water-sync"
	case types.DeviceModeFilter:
	case types.DeviceModeProbeAlarm:
		icon = "mdi:bell"
	case types.DeviceModeAlarm:
		icon = "mdi:bell"
	case types.DeviceModeThunder:
		icon = "mdi:weather-lightning"
	}

	return
}

const suffix = ""

func (profiMqtt *ProfiluxMqtt) UpdateHomeAssistant(controllerRepo repo.Controller, mqttClient mqtt.Client, log logger.ILog, forceUpdate bool) {
	info, _ := controllerRepo.GetInfo()
	deviceId := GetDeviceID(string(info.Model), info.DeviceAddress)
	deviceName := string(info.Model) + suffix
	device := Device{
		Identifiers:  deviceId,
		Version:      fmt.Sprintf("%.2f", info.SoftwareVersion),
		Name:         deviceName,
		Model:        string(info.Model),
		Manufacturer: "GHL",
	}

	config := HaStateConfig{
		HaBaseConfig: HaBaseConfig{
			Device:              device,
			Name:                fmt.Sprintf("%s Alarm", deviceName),
			UniqueId:            strings.ToLower(fmt.Sprintf("%s_alarm", deviceId)),
			AvailabilityTopic:   StatusTopic,
			PayloadAvailable:    "online",
			PayloadNotAvailable: "offline",
			DeviceClass:         "problem",
		},
		StateTopic: fmt.Sprintf("profiluxmqtt/%s/Controller/alarm", deviceId),
	}

	msg, _ := json.Marshal(config)
	profiMqtt.publishHA(mqttClient, log, "binary_sensor", deviceId, "Alarm", msg, forceUpdate)

	modeConfig := HaStateConfig{
		HaBaseConfig: HaBaseConfig{
			Device:              device,
			Name:                fmt.Sprintf("%s Mode", deviceName),
			UniqueId:            strings.ToLower(fmt.Sprintf("%s_mode", deviceId)),
			AvailabilityTopic:   StatusTopic,
			PayloadAvailable:    "online",
			PayloadNotAvailable: "offline",
		},
		StateTopic: fmt.Sprintf("profiluxmqtt/%s/Controller/mode", deviceId),
	}

	modeMsg, _ := json.Marshal(modeConfig)
	profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, "Mode", modeMsg, forceUpdate)

	modeSocketsConfig := HaSwitchConfig{
		HaBaseConfig: HaBaseConfig{
			Device:              device,
			Name:                fmt.Sprintf("%s Manual Sockets", deviceName),
			UniqueId:            strings.ToLower(fmt.Sprintf("%s_manualsockets", deviceId)),
			AvailabilityTopic:   StatusTopic,
			PayloadAvailable:    "online",
			PayloadNotAvailable: "offline",
		},
		StateTopic:   fmt.Sprintf("profiluxmqtt/%s/Controller/ManualSockets/state", deviceId),
		CommandTopic: fmt.Sprintf("profiluxmqtt/%s/Controller/ManualSockets/command", deviceId),
	}

	modeSocketMsg, _ := json.Marshal(modeSocketsConfig)
	profiMqtt.publishHA(mqttClient, log, "switch", deviceId, "ManualSockets", modeSocketMsg, forceUpdate)

	feedButtonConfig := HaButtonConfig{
		HaBaseConfig: HaBaseConfig{
			Device:              device,
			Name:                fmt.Sprintf("%s Feed Pause", deviceName),
			UniqueId:            fmt.Sprintf("%s_feedpause_button", deviceId),
			AvailabilityTopic:   StatusTopic,
			PayloadAvailable:    "online",
			PayloadNotAvailable: "offline",
			Icon:                "mdi:shaker",
		},
		CommandTopic: fmt.Sprintf("profiluxmqtt/%s/Controller/feedpause", deviceId),
		StateTopic:   StatusTopic,
	}

	feedButtonMsg, _ := json.Marshal(feedButtonConfig)
	profiMqtt.publishHA(mqttClient, log, "button", deviceId, "FeedPause", feedButtonMsg, forceUpdate)

	for _, p := range info.Maintenance {
		name := fmt.Sprintf("Maintenance%d", p.Index)

		buttonConfig := HaSwitchConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Maintenance %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_button", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				Icon:                "mdi:wrench",
			},
			CommandTopic: fmt.Sprintf("profiluxmqtt/%s/Maintenance/%d/command", deviceId, p.Index),
			StateTopic:   fmt.Sprintf("profiluxmqtt/%s/Maintenance/%d/state", deviceId, p.Index),
		}
		msg, _ := json.Marshal(buttonConfig)
		profiMqtt.publishHA(mqttClient, log, "switch", deviceId, name, msg, forceUpdate)
	}

	for _, p := range info.Reminders {
		name := fmt.Sprintf("Reminder%d", p.Index)

		buttonConfig := HaButtonConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Reminder Reset %s", deviceName, p.Text),
				UniqueId:            fmt.Sprintf("%s_%s_button", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				Icon:                "mdi:restart",
			},
			CommandTopic: fmt.Sprintf("profiluxmqtt/%s/Reminders/%d/reset", deviceId, p.Index),
			StateTopic:   StatusTopic,
		}

		msg, _ := json.Marshal(buttonConfig)
		profiMqtt.publishHA(mqttClient, log, "button", deviceId, name, msg, forceUpdate)

		stateConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Reminder Overdue %s", deviceName, p.Text),
				UniqueId:            fmt.Sprintf("%s_%s_state", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         "problem",
				Icon:                "mdi:reminder",
			},
			StateTopic: fmt.Sprintf("profiluxmqtt/%s/Reminders/%d/state", deviceId, p.Index),
		}
		msg, _ = json.Marshal(stateConfig)
		profiMqtt.publishHA(mqttClient, log, "binary_sensor", deviceId, name, msg, forceUpdate)
	}

	probes, _ := controllerRepo.GetProbes()
	for _, p := range probes {
		name := p.ID
		alarmConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Probe Alarm %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_alarm", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         "problem",
			},
			StateTopic: fmt.Sprintf("profiluxmqtt/%s/Probes/%s/alarm", deviceId, name),
		}
		alarmMessage, _ := json.Marshal(alarmConfig)
		profiMqtt.publishHA(mqttClient, log, "binary_sensor", deviceId, name+"_Alarm", alarmMessage, forceUpdate)

		deviceClass := ""
		icon := ""
		switch p.SensorType {
		case types.SensorTypeTemperature:
			deviceClass = "temperature"
		case types.SensorTypeAirTemperature:
			deviceClass = "temperature"
		case types.SensorTypeHumidity:
			deviceClass = "humidity"
		case types.SensorTypeVoltage:
			deviceClass = "voltage"
		case types.SensorTypeConductivity:
			icon = "mdi:alpha-c-circle-outline"
		case types.SensorTypeConductivityF:
			icon = "mdi:alpha-c-circle-outline"
		case types.SensorTypeRedox:
			icon = "mdi:thermometer-probe"
		case types.SensorTypeOxygen:
			icon = "mdi:gas-cylinder"
		case types.SensorTypePH:
			icon = "mdi:ph"
		}

		stateConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Probe %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_state", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         deviceClass,
				Icon:                icon,
			},
			StateTopic:        fmt.Sprintf("profiluxmqtt/%s/Probes/%s/convertedvalue", deviceId, name),
			UnitOfMeasurement: p.Units,
		}
		msg, _ := json.Marshal(stateConfig)
		profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, name, msg, forceUpdate)

		setpointConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Probe Set %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_setpoint", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         deviceClass,
				Icon:                icon,
			},
			StateTopic:        fmt.Sprintf("profiluxmqtt/%s/Probes/%s/setpoint", deviceId, name),
			UnitOfMeasurement: p.Units,
		}
		msg2, _ := json.Marshal(setpointConfig)
		profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, name+"_setpoint", msg2, forceUpdate)

		minConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Probe Min %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_min", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         deviceClass,
				Icon:                icon,
			},
			StateTopic:        fmt.Sprintf("profiluxmqtt/%s/Probes/%s/min", deviceId, name),
			UnitOfMeasurement: p.Units,
		}
		msg3, _ := json.Marshal(minConfig)
		profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, name+"_min", msg3, forceUpdate)

		maxConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Probe max %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_max", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         deviceClass,
				Icon:                icon,
			},
			StateTopic:        fmt.Sprintf("profiluxmqtt/%s/Probes/%s/max", deviceId, name),
			UnitOfMeasurement: p.Units,
		}
		msg4, _ := json.Marshal(maxConfig)
		profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, name+"_max", msg4, forceUpdate)
	}

	profiMqtt.removeMissingAlarms(mqttClient, log, deviceId, models.ProbeType, "Probes", info.ProbeSlots, func(id string) error {
		_, err := controllerRepo.GetProbe(id)
		return err
	})

	profiMqtt.removeMissingAlarms(mqttClient, log, deviceId, models.LevelSensorType, "Level", info.LevelSlots, func(id string) error {
		_, err := controllerRepo.GetLevelSensor(id)
		return err
	})

	levelSensors, _ := controllerRepo.GetLevelSensors()
	for _, p := range levelSensors {
		name := p.ID
		stateConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Water Level %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_state", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
			},
			StateTopic: fmt.Sprintf("profiluxmqtt/%s/Level/%s/state", deviceId, name),
		}
		msgLevel, _ := json.Marshal(stateConfig)
		profiMqtt.publishHA(mqttClient, log, "binary_sensor", deviceId, name+"_State", msgLevel, forceUpdate)

		alarmConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Water Level Alarm %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_alarm", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         "problem",
			},
			StateTopic: fmt.Sprintf("profiluxmqtt/%s/Level/%s/alarm", deviceId, name),
		}
		msgAlarm, _ := json.Marshal(alarmConfig)
		profiMqtt.publishHA(mqttClient, log, "binary_sensor", deviceId, name+"_Alarm", msgAlarm, forceUpdate)

		clearAlarmConfig := HaButtonConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Water Level Clear %s Alarm", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_clear_button", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				Icon:                "mdi:restore",
			},
			CommandTopic: fmt.Sprintf("profiluxmqtt/%s/Level/%s/clearalarm", deviceId, name),
			StateTopic:   StatusTopic,
		}
		msgClearAlarm, _ := json.Marshal(clearAlarmConfig)
		profiMqtt.publishHA(mqttClient, log, "button", deviceId, name, msgClearAlarm, forceUpdate)

		if p.HasTwoInputs {
			stateConfig2 := HaStateConfig{
				HaBaseConfig: HaBaseConfig{
					Device:              device,
					Name:                fmt.Sprintf("%s Water Level 2 %s", deviceName, p.DisplayName),
					UniqueId:            fmt.Sprintf("%s_%s_state2", deviceId, name),
					AvailabilityTopic:   StatusTopic,
					PayloadAvailable:    "online",
					PayloadNotAvailable: "offline",
				},
				StateTopic: fmt.Sprintf("profiluxmqtt/%s/Level/%s/state2", deviceId, name),
			}
			config2Msg, _ := json.Marshal(stateConfig2)
			profiMqtt.publishHA(mqttClient, log, "binary_sensor", deviceId, name+"_State2", config2Msg, forceUpdate)
		}

		if p.HasWaterChange {
			waterChangeConfig := HaStateConfig{
				HaBaseConfig: HaBaseConfig{
					Device:              device,
					Name:                fmt.Sprintf("%s Water Change State %s", deviceName, p.DisplayName),
					UniqueId:            fmt.Sprintf("%s_%s_water_change", deviceId, name),
					AvailabilityTopic:   StatusTopic,
					PayloadAvailable:    "online",
					PayloadNotAvailable: "offline",
					Icon:                "mdi:water-sync",
				},
				StateTopic: fmt.Sprintf("profiluxmqtt/%s/Level/%s/waterchange", deviceId, name),
			}
			waterChangeMsg, _ := json.Marshal(waterChangeConfig)
			profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, name+"_WaterChange", waterChangeMsg, forceUpdate)

			startWaterChange := HaButtonConfig{
				HaBaseConfig: HaBaseConfig{
					Device:              device,
					Name:                fmt.Sprintf("%s Start Water Change %s", deviceName, p.DisplayName),
					UniqueId:            fmt.Sprintf("%s_%s_water_change_button", deviceId, name),
					AvailabilityTopic:   StatusTopic,
					PayloadAvailable:    "online",
					PayloadNotAvailable: "offline",
					Icon:                "mdi:water-sync",
				},
				CommandTopic: fmt.Sprintf("profiluxmqtt/%s/Level/%s/startwaterchange", deviceId, name),
				StateTopic:   StatusTopic,
			}
			msgStartWaterChange, _ := json.Marshal(startWaterChange)
			profiMqtt.publishHA(mqttClient, log, "button", deviceId, name+"_StartWaterChange", msgStartWaterChange, forceUpdate)
		}
	}

	sockets, _ := controllerRepo.GetSPorts()
	for _, p := range sockets {
		name := p.ID
		_, icon := GetSensorMode(p.Mode, controllerRepo)
		class := "outlet"

		stateConfig := HaSwitchConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Socket %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_state", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         class,
				Icon:                icon,
			},
			StateTopic:   fmt.Sprintf("profiluxmqtt/%s/SPorts/%s/state", deviceId, name),
			CommandTopic: fmt.Sprintf("profiluxmqtt/%s/SPorts/%s/command", deviceId, name),
		}
		msgLevel, _ := json.Marshal(stateConfig)
		profiMqtt.publishHA(mqttClient, log, "switch", deviceId, name, msgLevel, forceUpdate)
	}

	lightPorts, _ := controllerRepo.GetLPorts()
	for _, p := range lightPorts {
		name := p.ID
		if p.DisplayName == "" {
			p.DisplayName = p.ID
		}

		class, icon := GetSensorMode(p.Mode, controllerRepo)
		stateConfig := HaStateConfig{
			HaBaseConfig: HaBaseConfig{
				Device:              device,
				Name:                fmt.Sprintf("%s Variable Socket %s", deviceName, p.DisplayName),
				UniqueId:            fmt.Sprintf("%s_%s_state", deviceId, name),
				AvailabilityTopic:   StatusTopic,
				PayloadAvailable:    "online",
				PayloadNotAvailable: "offline",
				DeviceClass:         class,
				Icon:                icon,
			},
			StateTopic:        fmt.Sprintf("profiluxmqtt/%s/LPorts/%s/state", deviceId, name),
			UnitOfMeasurement: "%",
		}
		msgLevel, _ := json.Marshal(stateConfig)
		profiMqtt.publishHA(mqttClient, log, "sensor", deviceId, name, msgLevel, forceUpdate)
	}
}

func (profiMqtt *ProfiluxMqtt) removeMissingAlarms(mqttClient mqtt.Client, log logger.ILog, deviceID, modelType, group string, slots int, lookup func(string) error) {
	for index := 0; index < slots; index++ {
		id := models.GetID(modelType, index)
		if lookup(id) != repo.ErrNotFound {
			continue
		}
		configTopic := fmt.Sprintf("homeassistant/binary_sensor/%s/%s_Alarm/config", deviceID, id)
		stateTopic := fmt.Sprintf("%s/%s/%s/alarm", deviceID, group, id)
		profiMqtt.publish(mqttClient, log, configTopic, "", true, false)
		profiMqtt.PublishMQTT(mqttClient, log, stateTopic, "", false)
	}
}
