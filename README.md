# IoT-laptop-monitor

A comprehensive Go application that monitors laptop sensors (temperature, brightness, sound, microphone status) and publishes the data to an MQTT broker for IoT integration.

## 🌟 Features

- **Cross-Platform Support**: Works on Linux, macOS, and Windows
- **Real-time Monitoring**: Continuous sensor data collection with configurable intervals
- **MQTT Integration**: Reliable IoT communication using Eclipse Paho MQTT client
- **JSON Data Format**: Structured sensor data for easy integration
- **Modular Architecture**: Easy to extend with additional sensors
- **Error Handling**: Robust error handling and fallback mechanisms

## 📊 Monitored Sensors

| Sensor | Description | Units |
|--------|-------------|-------|
| **Temperature** | CPU/System temperature | °C |
| **Brightness** | Screen brightness level | % (0-100) |
| **Sound Level** | Audio output volume | % (0-100) |
| **Microphone Status** | Active microphone usage | Boolean |

## 🛠️ Prerequisites

### Go Dependencies

```bash
go mod init laptop-sensor-mqtt
go get github.com/eclipse/paho.mqtt.golang
```

### System Requirements

#### Linux
- `lsof` (usually pre-installed)
- `amixer` from ALSA utils
- Access to `/sys/class/thermal/` and `/sys/class/backlight/`

#### macOS
- `brightness` command (optional): `brew install brightness`
- System permissions for hardware access
- Xcode command line tools

#### Windows
- PowerShell execution policy enabled
- WMI access (usually available by default)

## 🚀 Installation

1. **Clone or download the script**
2. **Initialize Go module**:
   ```bash
   go mod init laptop-sensor-mqtt
   go get github.com/eclipse/paho.mqtt.golang
   ```
3. **Configure MQTT settings** in the `main()` function

## ⚙️ Configuration

Update the configuration in `main()` function:

```go
  config := &Config{
		MQTTBroker:   "localhost",       
		MQTTPort:     1883,               
		MQTTClientID: "laptop-tantan", // client ID
		MQTTTopic:    "sensors/laptop",   // MQTT topic for publishing
		DeviceID:     "laptop-1",       // device identifier
		Username:     "",                 // MQTT username (if required)
		Password:     "",                 // MQTT password (if required)
	}
```

### MQTT Broker Options

- **Local**: Mosquitto, Eclipse Mosquitto
- **Cloud**: AWS IoT Core, Azure IoT Hub, Google Cloud IoT
- **Self-hosted**: HiveMQ, EMQX

## 🏃‍♂️ Usage

### Basic Usage

```bash
go run main.go
```

### Build and Run

```bash
# Build executable
go build -o sensor-monitor

# Run executable
./sensor-monitor        # Linux/macOS
sensor-monitor.exe      # Windows
```

## 📡 Data Format

The application publishes JSON data to the configured MQTT topic:

```json
{
  "timestamp": 1754787080,
  "temperature": 56.7,
  "brightness": 79,
  "sound_level": 68.0,
  "microphone_active": true,
  "device_id": "laptop-001"
}
```

### Field Descriptions

- `timestamp`: Unix timestamp of the reading
- `temperature`: CPU/system temperature in Celsius
- `brightness`: Screen brightness as percentage (0-100)
- `sound_level`: Audio output volume as percentage (0-100)
- `microphone_active`: Boolean indicating if microphone is in use
- `device_id`: Configured device identifier

## 🔧 Platform-Specific Implementation

### Linux
- **Temperature**: Reads from `/sys/class/thermal/thermal_zone0/temp`
- **Brightness**: Reads from `/sys/class/backlight/*/brightness`
- **Sound**: Uses `amixer` command
- **Microphone**: Checks `/dev/snd/` device usage with `lsof`

### macOS
- **Temperature**: Uses `powermetrics` or `ioreg` commands
- **Brightness**: Uses `brightness` command or AppleScript
- **Sound**: Uses AppleScript to query system volume
- **Microphone**: Checks audio process usage

### Windows
- **Temperature**: WMI query to `MSAcpi_ThermalZoneTemperature`
- **Brightness**: WMI query to video controller
- **Sound**: PowerShell volume queries
- **Microphone**: Checks `audiodg.exe` process

## 🛡️ Error Handling

The application includes comprehensive error handling:

- **Connection failures**: Automatic MQTT reconnection attempts
- **Sensor read failures**: Fallback to default/previous values
- **Platform incompatibility**: Graceful degradation with logging
- **Permission issues**: Clear error messages and suggestions

## 🔍 Troubleshooting

### Common Issues

#### Permission Denied Errors (Linux/macOS)
```bash
# Add user to required groups
sudo usermod -a -G audio,video $USER

# For temperature reading on some systems
sudo chmod +r /sys/class/thermal/thermal_zone*/temp
```

#### MQTT Connection Issues
- Verify broker address and port
- Check firewall settings
- Validate credentials if using authentication
- Test with MQTT client tools (mosquitto_pub/mosquitto_sub)

#### Sensor Reading Issues
```bash
# Test individual components
cat /sys/class/thermal/thermal_zone0/temp  # Linux temperature
amixer get Master                          # Linux audio
brightness -l                             # macOS brightness
```

## 📈 Extending the Application

### Adding New Sensors

1. Create a new method in `SensorReader`:
   ```go
   func (sr *SensorReader) readNewSensor() float64 {
       // Implementation
   }
   ```

2. Update `SensorData` struct:
   ```go
   type SensorData struct {
       // existing fields...
       NewSensor float64 `json:"new_sensor"`
   }
   ```

3. Update `readAllSensors()` method

### Integration Examples

#### EdgeX Foundry Integration
- Adapt the sensor reading methods for EdgeX device services
- Use EdgeX SDK for Go to create a proper device service
- Implement EdgeX device profiles for sensor definitions

#### Home Automation
- Integrate with Home Assistant via MQTT discovery
- Create automation rules based on sensor thresholds
- Build dashboards using Grafana + InfluxDB

#### Industrial IoT
- Scale to multiple devices with fleet management
- Add data validation and quality checks
- Implement time-series data storage

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Submit a pull request

## 📄 License

Apache License - see LICENSE file for details

## 🆘 Support

- **Issues**: Create GitHub issues for bugs or feature requests
- **Discussions**: Use GitHub discussions for questions
- **Documentation**: Check inline code comments for detailed explanations

## 🔗 Related Projects

- [Eclipse Paho MQTT Go](https://github.com/eclipse/paho.mqtt.golang)
- [EdgeX Foundry](https://www.edgexfoundry.org/)
- [Mosquitto MQTT Broker](https://mosquitto.org/)

---

**Built with ❤️ for IoT and embedded systems development**
