package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// SensorData represents the expected JSON payload from sensors
// You can extend this struct as needed
// Example: {"temperature": 23.2, "humidity": 43.7}
type SensorData struct {
	Temperature float64 `json:"temperature,omitempty"`
	Humidity    float64 `json:"humidity,omitempty"`
	PM25        float64 `json:"pm25,omitempty"`
	PM10        float64 `json:"pm10,omitempty"`
}

var mqttClient mqtt.Client

func sensorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "Only POST allowed")
		return
	}

	var data SensorData
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&data)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Invalid JSON: %v", err)
		return
	}

	log.Printf("Received sensor data: %+v", data)

	// Publish to MQTT
	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("Failed to marshal sensor data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	topic := "homeassistant/sensor/feinstaub/state"
	token := mqttClient.Publish(topic, 1, true, payload)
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
	mqttClient = connectMQTT()
	publishDiscoveryConfig()
	http.HandleFunc("/sensor", sensorHandler)
	port := 8080
	log.Printf("Listening on :%d", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}
