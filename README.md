# feinstaub2mqtt

A Go service that receives sensor data via HTTP POST, specifically designed as a receiver for the "send data to rest api" functionality of the airrohr-firmware from [opendata-stuttgart/sensors-software](https://github.com/opendata-stuttgart/sensors-software). It translates the received data for Home Assistant and publishes it to MQTT using Home Assistant's MQTT Discovery protocol. This allows your sensor data (e.g., temperature, humidity, PM2.5, PM10) to appear as native Home Assistant sensors automatically.

## Features
- HTTP endpoint for sensor data (`/sensor`)
- Publishes sensor data as JSON to MQTT
- Home Assistant MQTT Discovery support for multiple sensors (temperature, humidity, PM2.5, PM10)
- Easily extensible for more sensor types

## Usage

### 1. Prerequisites
- Go 1.18+
- An MQTT broker (e.g., Mosquitto) accessible to this service
- Home Assistant with MQTT integration enabled

### 2. Build
```
go build main.go
```

### 3. Run
Set the MQTT broker address (optional, defaults to `tcp://localhost:1883`):
```
export MQTT_BROKER=tcp://your-mqtt-broker:1883
./main
```

### 4. Send Sensor Data
Send a POST request with your sensor data as JSON:
```
curl -X POST -H 'Content-Type: application/json' \
  -d '{
    "sensordatavalues": [
      {"value_type": "temperature", "value": "22.5"},
      {"value_type": "humidity", "value": "40.1"},
      {"value_type": "SDS_P2", "value": "12.3"},
      {"value_type": "SDS_P1", "value": "20.5"}
    ]
  }' \
  http://localhost:8080/sensor
```

### 5. Home Assistant
- The service publishes Home Assistant MQTT Discovery configs for each sensor.
- After sending data, new sensors will appear in Home Assistant under the device "Feinstaub Sensor".

## Extending
To add more sensor types, extend the `SensorData` struct in `main.go` and add a new discovery config in `publishDiscoveryConfig()`.

## License
MIT
