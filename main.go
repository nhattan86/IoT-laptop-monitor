package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// SensorData represents the structure of sensor readings
type SensorData struct {
	Timestamp   int64   `json:"timestamp"`
	Temperature float64 `json:"temperature"`
	Brightness  int     `json:"brightness"`
	Sound       float64 `json:"sound_level"`
	MicStatus   bool    `json:"microphone_active"`
	DeviceID    string  `json:"device_id"`
}

// Config holds MQTT and sensor configuration
type Config struct {
	MQTTBroker   string
	MQTTPort     int
	MQTTClientID string
	MQTTTopic    string
	DeviceID     string
	Username     string
	Password     string
}

// SensorReader interface for different sensor implementations
type SensorReader struct {
	config *Config
	client mqtt.Client
}

func NewSensorReader(config *Config) *SensorReader {
	return &SensorReader{
		config: config,
	}
}

// Initialize MQTT connection
func (sr *SensorReader) initMQTT() error {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", sr.config.MQTTBroker, sr.config.MQTTPort))
	opts.SetClientID(sr.config.MQTTClientID)
	opts.SetUsername(sr.config.Username)
	opts.SetPassword(sr.config.Password)
	opts.SetDefaultPublishHandler(sr.messagePubHandler)
	opts.OnConnect = sr.connectHandler
	opts.OnConnectionLost = sr.connectLostHandler

	sr.client = mqtt.NewClient(opts)
	if token := sr.client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %v", token.Error())
	}

	return nil
}

func (sr *SensorReader) messagePubHandler(client mqtt.Client, msg mqtt.Message) {
	log.Printf("Received message: %s from topic: %s\n", msg.Payload(), msg.Topic())
}

func (sr *SensorReader) connectHandler(client mqtt.Client) {
	log.Println("Connected to MQTT broker")
}

func (sr *SensorReader) connectLostHandler(client mqtt.Client, err error) {
	log.Printf("Connection lost: %v", err)
}

// Read CPU temperature (Linux/macOS specific)
func (sr *SensorReader) readTemperature() float64 {
	switch runtime.GOOS {
	case "linux":
		return sr.readLinuxTemperature()
	case "darwin":
		return sr.readMacOSTemperature()
	case "windows":
		return sr.readWindowsTemperature()
	default:
		log.Println("Temperature reading not supported on this OS")
		return 0.0
	}
}

func (sr *SensorReader) readLinuxTemperature() float64 {
	// Try to read from thermal zone (common path)
	cmd := exec.Command("sh", "-c", "cat /sys/class/thermal/thermal_zone0/temp 2>/dev/null || echo '0'")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("Error reading temperature: %v", err)
		return 0.0
	}

	tempStr := strings.TrimSpace(string(output))
	temp, err := strconv.ParseFloat(tempStr, 64)
	if err != nil {
		return 0.0
	}

	// Convert from millidegrees to degrees Celsius
	return temp / 1000.0
}

func (sr *SensorReader) readMacOSTemperature() float64 {
	// Using powermetrics or system_profiler for macOS
	cmd := exec.Command("sh", "-c", "sudo powermetrics --sample-count 1 --sample-interval 1000 | grep 'CPU die temperature' | awk '{print $4}' | head -1")
	output, err := cmd.Output()
	if err != nil {
		// Fallback method
		log.Printf("powermetrics failed, trying alternative: %v", err)
		return sr.readMacOSTemperatureAlt()
	}

	tempStr := strings.TrimSpace(string(output))
	temp, err := strconv.ParseFloat(tempStr, 64)
	if err != nil {
		return sr.readMacOSTemperatureAlt()
	}

	return temp
}

func (sr *SensorReader) readMacOSTemperatureAlt() float64 {
	// Alternative method using ioreg
	cmd := exec.Command("ioreg", "-n", "IOHWSensor", "-r")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("Error reading temperature with ioreg: %v", err)
		return 25.0 // Return room temperature as fallback
	}

	// Parse the output for temperature values (simplified)
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "temperature") && strings.Contains(line, "current-value") {
			// Extract temperature value (this is a simplified parser)
			return 35.0 // Placeholder - real implementation would parse the hex value
		}
	}

	return 25.0 // Fallback room temperature
}

func (sr *SensorReader) readWindowsTemperature() float64 {
	// Using WMI on Windows
	cmd := exec.Command("wmic", "/namespace:\\\\root\\wmi", "PATH", "MSAcpi_ThermalZoneTemperature", "get", "CurrentTemperature", "/value")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("Error reading Windows temperature: %v", err)
		return 25.0 // Fallback
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "CurrentTemperature=") {
			tempStr := strings.TrimPrefix(line, "CurrentTemperature=")
			tempStr = strings.TrimSpace(tempStr)
			temp, err := strconv.ParseFloat(tempStr, 64)
			if err == nil {
				// Convert from decikelvin to Celsius
				return (temp/10.0) - 273.15
			}
		}
	}

	return 25.0 // Fallback
}

// Read screen brightness
func (sr *SensorReader) readBrightness() int {
	switch runtime.GOOS {
	case "linux":
		return sr.readLinuxBrightness()
	case "darwin":
		return sr.readMacOSBrightness()
	case "windows":
		return sr.readWindowsBrightness()
	default:
		return 50 // Default brightness percentage
	}
}

func (sr *SensorReader) readLinuxBrightness() int {
	cmd := exec.Command("sh", "-c", "cat /sys/class/backlight/*/brightness 2>/dev/null | head -1")
	output, err := cmd.Output()
	if err != nil {
		return 50
	}

	brightness, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 50
	}

	// Get max brightness to calculate percentage
	cmd = exec.Command("sh", "-c", "cat /sys/class/backlight/*/max_brightness 2>/dev/null | head -1")
	maxOutput, err := cmd.Output()
	if err != nil {
		return brightness * 100 / 255 // Assume max 255 if we can't read max
	}

	maxBrightness, err := strconv.Atoi(strings.TrimSpace(string(maxOutput)))
	if err != nil || maxBrightness == 0 {
		return brightness * 100 / 255
	}

	return brightness * 100 / maxBrightness
}

func (sr *SensorReader) readMacOSBrightness() int {
	cmd := exec.Command("brightness", "-l")
	output, err := cmd.Output()
	if err != nil {
		// Try alternative method
		return sr.readMacOSBrightnessAlt()
	}

	// Parse brightness output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "brightness") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				brightness, err := strconv.ParseFloat(parts[1], 64)
				if err == nil {
					return int(brightness * 100)
				}
			}
		}
	}

	return 50
}

func (sr *SensorReader) readMacOSBrightnessAlt() int {
	// Alternative method using system_profiler or osascript
	cmd := exec.Command("osascript", "-e", "tell application \"System Events\" to get brightness of display 1")
	output, err := cmd.Output()
	if err != nil {
		return 50
	}

	brightness, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 50
	}

	return int(brightness * 100)
}

func (sr *SensorReader) readWindowsBrightness() int {
	// Using WMI to get brightness
	cmd := exec.Command("wmic", "path", "Win32_VideoController", "get", "VideoModeDescription", "/value")
	output, err := cmd.Output()
	if err != nil {
		return 50
	}

	// This is a simplified implementation
	// Real Windows brightness reading requires more complex WMI queries
	_ = output
	return 50 // Placeholder
}

// Read sound level (simplified - using system audio info)
func (sr *SensorReader) readSoundLevel() float64 {
	switch runtime.GOOS {
	case "linux":
		return sr.readLinuxSoundLevel()
	case "darwin":
		return sr.readMacOSSoundLevel()
	case "windows":
		return sr.readWindowsSoundLevel()
	default:
		return 0.0
	}
}

func (sr *SensorReader) readLinuxSoundLevel() float64 {
	// Using amixer to get current volume/input levels
	cmd := exec.Command("amixer", "get", "Master")
	output, err := cmd.Output()
	if err != nil {
		return 0.0
	}

	// Parse amixer output for volume level
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "%") && strings.Contains(line, "[") {
			// Extract percentage
			start := strings.Index(line, "[") + 1
			end := strings.Index(line, "%]")
			if start > 0 && end > start {
				volumeStr := line[start:end]
				volume, err := strconv.ParseFloat(volumeStr, 64)
				if err == nil {
					return volume
				}
			}
		}
	}

	return 0.0
}

func (sr *SensorReader) readMacOSSoundLevel() float64 {
	cmd := exec.Command("osascript", "-e", "output volume of (get volume settings)")
	output, err := cmd.Output()
	if err != nil {
		return 0.0
	}

	volume, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0.0
	}

	return volume
}

func (sr *SensorReader) readWindowsSoundLevel() float64 {
	// Using PowerShell to get audio levels
	cmd := exec.Command("powershell", "-Command", "[audio]::Volume * 100")
	output, err := cmd.Output()
	if err != nil {
		return 0.0
	}

	volume, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0.0
	}

	return volume
}

// Check microphone status
func (sr *SensorReader) checkMicrophoneStatus() bool {
	switch runtime.GOOS {
	case "linux":
		return sr.checkLinuxMicStatus()
	case "darwin":
		return sr.checkMacOSMicStatus()
	case "windows":
		return sr.checkWindowsMicStatus()
	default:
		return false
	}
}

func (sr *SensorReader) checkLinuxMicStatus() bool {
	// Check if any process is using the microphone
	cmd := exec.Command("lsof", "/dev/snd/controlC0")
	err := cmd.Run()
	return err == nil
}

func (sr *SensorReader) checkMacOSMicStatus() bool {
	// Check microphone access permissions and active usage
	cmd := exec.Command("lsof", "/dev/null") // Placeholder - real implementation would check audio processes
	err := cmd.Run()
	return err == nil
}

func (sr *SensorReader) checkWindowsMicStatus() bool {
	// Check Windows audio processes
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq audiodg.exe")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return strings.Contains(string(output), "audiodg.exe")
}

// Read all sensors and create SensorData struct
func (sr *SensorReader) readAllSensors() *SensorData {
	return &SensorData{
		Timestamp:   time.Now().Unix(),
		Temperature: sr.readTemperature(),
		Brightness:  sr.readBrightness(),
		Sound:       sr.readSoundLevel(),
		MicStatus:   sr.checkMicrophoneStatus(),
		DeviceID:    sr.config.DeviceID,
	}
}

// Publish sensor data to MQTT
func (sr *SensorReader) publishSensorData(data *SensorData) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal sensor data: %v", err)
	}

	token := sr.client.Publish(sr.config.MQTTTopic, 0, false, jsonData)
	token.Wait()

	if token.Error() != nil {
		return fmt.Errorf("failed to publish to MQTT: %v", token.Error())
	}

	log.Printf("Published sensor data: %s", jsonData)
	return nil
}

// Start continuous monitoring
func (sr *SensorReader) startMonitoring(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Starting sensor monitoring with %v interval", interval)

	for {
		select {
		case <-ticker.C:
			sensorData := sr.readAllSensors()
			if err := sr.publishSensorData(sensorData); err != nil {
				log.Printf("Error publishing sensor data: %v", err)
			}
		}
	}
}

func main() {
	// Configuration
	config := &Config{
		MQTTBroker:   "localhost",       
		MQTTPort:     1883,               
		MQTTClientID: "laptop-tantan", // client ID
		MQTTTopic:    "sensors/laptop",   // MQTT topic for publishing
		DeviceID:     "laptop-1",       // device identifier
		Username:     "",                 // MQTT username (if required)
		Password:     "",                 // MQTT password (if required)
	}

	// Create sensor reader
	sensorReader := NewSensorReader(config)

	// Initialize MQTT connection
	if err := sensorReader.initMQTT(); err != nil {
		log.Fatalf("Failed to initialize MQTT: %v", err)
	}
	defer sensorReader.client.Disconnect(250)

	// Test single reading
	log.Println("Testing sensor readings...")
	testData := sensorReader.readAllSensors()
	log.Printf("Test reading: Temp=%.2f°C, Brightness=%d%%, Sound=%.1f%%, Mic=%t",
		testData.Temperature, testData.Brightness, testData.Sound, testData.MicStatus)

	// Start continuous monitoring (every 30 seconds)
	sensorReader.startMonitoring(30 * time.Second)
}
