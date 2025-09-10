package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// SensorData represents the internal structure for Home Assistant and MQTT
// All fields are optional and will be omitted if not present
// PM2.5 and PM10 are mapped from SDS_P2 and SDS_P1, respectively
type SensorData struct {
	Temperature float64 `json:"temperature,omitempty"`
	Humidity    float64 `json:"humidity,omitempty"`
	PM25        float64 `json:"pm25,omitempty"`
	PM10        float64 `json:"pm10,omitempty"`
}

// LuftdatenPayload matches the incoming JSON from Luftdaten/Feinstaubsensor
// Only the fields we care about are included
// Example:
//
//	{
//	  "esp8266id": "...",
//	  "software_version": "...",
//	  "sensordatavalues": [
//	    {"value_type": "SDS_P1", "value": "8.63"},
//	    {"value_type": "temperature", "value": "19.82"},
//	    ...
//	  ]
//	}
type LuftdatenPayload struct {
	Sensordatavalues []struct {
		ValueType string `json:"value_type"`
		Value     string `json:"value"`
	} `json:"sensordatavalues"`
}

// parseLuftdatenPayload extracts SensorData from LuftdatenPayload
func parseLuftdatenPayload(payload *LuftdatenPayload) SensorData {
	var data SensorData
	for _, v := range payload.Sensordatavalues {
		switch v.ValueType {
		case "temperature":
			if f, err := parseFloat(v.Value); err == nil {
				data.Temperature = f
			}
		case "humidity":
			if f, err := parseFloat(v.Value); err == nil {
				data.Humidity = f
			}
		case "SDS_P1": // PM10
			if f, err := parseFloat(v.Value); err == nil {
				data.PM10 = f
			}
		case "SDS_P2": // PM2.5
			if f, err := parseFloat(v.Value); err == nil {
				data.PM25 = f
			}
		}
	}
	return data
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

var mqttClient mqtt.Client

func sensorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "Only POST allowed")
		return
	}

	var payload LuftdatenPayload
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Invalid JSON: %v", err)
		return
	}

	data := parseLuftdatenPayload(&payload)
	log.Printf("Received sensor data: %+v", data)

	// Publish to MQTT
	mqttPayload, err := json.Marshal(data)
	if err != nil {
		log.Printf("Failed to marshal sensor data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	topic := "homeassistant/sensor/feinstaub/state"
	token := mqttClient.Publish(topic, 1, true, mqttPayload)
	if token.WaitTimeout(5*time.Second) && token.Error() != nil {
		log.Printf("Failed to publish to MQTT: %v", token.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func connectMQTT() mqtt.Client {
	broker := os.Getenv("MQTT_BROKER")
	if broker == "" {
		broker = "tcp://localhost:1883"
	}
	clientID := "feinstaub2mqtt"
	opts := mqtt.NewClientOptions().AddBroker(broker).SetClientID(clientID)
	opts.SetAutoReconnect(true)
	opts.SetCleanSession(true)

	client := mqtt.NewClient(opts)
	token := client.Connect()
	if token.Wait() && token.Error() != nil {
		log.Fatalf("Failed to connect to MQTT broker: %v", token.Error())
	}
	log.Printf("Connected to MQTT broker at %s", broker)
	return client
}

func publishDiscoveryConfig() {
	device := map[string]interface{}{
		"identifiers":  []string{"feinstaub01"},
		"name":         "Feinstaub Sensor",
		"manufacturer": "Custom",
		"model":        "feinstaub2mqtt",
	}

	sensors := []struct {
		Topic  string
		Config map[string]interface{}
	}{
		{
			Topic: "homeassistant/sensor/feinstaub_temperature/config",
			Config: map[string]interface{}{
				"device_class":        "temperature",
				"state_topic":         "homeassistant/sensor/feinstaub/state",
				"unit_of_measurement": "°C",
				"value_template":      "{{ value_json.temperature }}",
				"unique_id":           "feinstaub_temp_01",
				"name":                "Feinstaub Temperature",
				"device":              device,
			},
		},
		{
			Topic: "homeassistant/sensor/feinstaub_humidity/config",
			Config: map[string]interface{}{
				"device_class":        "humidity",
				"state_topic":         "homeassistant/sensor/feinstaub/state",
				"unit_of_measurement": "%",
				"value_template":      "{{ value_json.humidity }}",
				"unique_id":           "feinstaub_humidity_01",
				"name":                "Feinstaub Humidity",
				"device":              device,
			},
		},
		{
			Topic: "homeassistant/sensor/feinstaub_pm25/config",
			Config: map[string]interface{}{
				"device_class":        "pm25",
				"state_topic":         "homeassistant/sensor/feinstaub/state",
				"unit_of_measurement": "µg/m³",
				"value_template":      "{{ value_json.pm25 }}",
				"unique_id":           "feinstaub_pm25_01",
				"name":                "Feinstaub PM2.5",
				"device":              device,
			},
		},
		{
			Topic: "homeassistant/sensor/feinstaub_pm10/config",
			Config: map[string]interface{}{
				"device_class":        "pm10",
				"state_topic":         "homeassistant/sensor/feinstaub/state",
				"unit_of_measurement": "µg/m³",
				"value_template":      "{{ value_json.pm10 }}",
				"unique_id":           "feinstaub_pm10_01",
				"name":                "Feinstaub PM10",
				"device":              device,
			},
		},
	}

	for _, sensor := range sensors {
		payload, err := json.Marshal(sensor.Config)
		if err != nil {
			log.Printf("Failed to marshal discovery config for %s: %v", sensor.Topic, err)
			continue
		}
		token := mqttClient.Publish(sensor.Topic, 1, true, payload)
		if token.WaitTimeout(5*time.Second) && token.Error() != nil {
			log.Printf("Failed to publish discovery config to %s: %v", sensor.Topic, token.Error())
		} else {
			log.Printf("Published Home Assistant discovery config to %s", sensor.Topic)
		}
	}
}

func main() {
	var port int
	flag.IntVar(&port, "port", 8080, "Port for HTTP server")
	flag.Parse()

	mqttClient = connectMQTT()
	publishDiscoveryConfig()
	http.HandleFunc("/sensor", sensorHandler)
	log.Printf("Listening on :%d", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}
