package storages

import (
	"math"
	mrand "math/rand"
	"sync"
	"time"

	"github.com/spf13/viper"
)

// Sensor represents a hardware sensor reading.
type Sensor struct {
	ODataID      string       `json:"@odata.id"`
	ODataType    string       `json:"@odata.type"`
	ID           string       `json:"Id"`
	Name         string       `json:"Name"`
	Reading      float64      `json:"Reading"`
	ReadingUnits string       `json:"ReadingUnits"`
	Status       SensorStatus `json:"Status"`
	Thresholds   *Thresholds  `json:"Thresholds,omitempty"`
}

type SensorStatus struct {
	State  string `json:"State"`
	Health string `json:"Health"`
}

type Thresholds struct {
	UpperCritical *Threshold `json:"UpperCritical,omitempty"`
	UpperCaution  *Threshold `json:"UpperCaution,omitempty"`
}

type Threshold struct {
	Reading float64 `json:"Reading"`
}

// SensorStore manages sensor data.
type SensorStore struct {
	mu      sync.RWMutex
	sensors map[string]*Sensor
}

func newSensorStore() *SensorStore {
	s := &SensorStore{sensors: make(map[string]*Sensor)}
	s.sensors["CPU_Temp"] = &Sensor{
		ODataID: "/redfish/v1/Chassis/chassis/Sensors/CPU_Temp", ODataType: "#Sensor.v1_7_0.Sensor",
		ID: "CPU_Temp", Name: "CPU Temperature", Reading: 42.0, ReadingUnits: "Cel",
		Status:     SensorStatus{State: "Enabled", Health: "OK"},
		Thresholds: &Thresholds{UpperCritical: &Threshold{Reading: 95}, UpperCaution: &Threshold{Reading: 80}},
	}
	s.sensors["Fan0"] = &Sensor{
		ODataID: "/redfish/v1/Chassis/chassis/Sensors/Fan0", ODataType: "#Sensor.v1_7_0.Sensor",
		ID: "Fan0", Name: "System Fan 0", Reading: 5200, ReadingUnits: "RPM",
		Status: SensorStatus{State: "Enabled", Health: "OK"},
	}
	s.sensors["Inlet_Temp"] = &Sensor{
		ODataID: "/redfish/v1/Chassis/chassis/Sensors/Inlet_Temp", ODataType: "#Sensor.v1_7_0.Sensor",
		ID: "Inlet_Temp", Name: "Inlet Temperature", Reading: 28.5, ReadingUnits: "Cel",
		Status:     SensorStatus{State: "Enabled", Health: "OK"},
		Thresholds: &Thresholds{UpperCritical: &Threshold{Reading: 45}, UpperCaution: &Threshold{Reading: 38}},
	}
	return s
}

func (s *SensorStore) simulateLoop() {
	interval := time.Duration(viper.GetInt("sensor.interval_seconds")) * time.Second
	tempFlux := viper.GetFloat64("sensor.temperature_fluctuation")
	fanFlux := viper.GetFloat64("sensor.fan_fluctuation")
	ticker := time.NewTicker(interval)
	for range ticker.C {
		s.mu.Lock()
		for _, sensor := range s.sensors {
			switch sensor.ReadingUnits {
			case "Cel":
				sensor.Reading += (mrand.Float64() - 0.5) * tempFlux
				sensor.Reading = math.Round(sensor.Reading*10) / 10
			case "RPM":
				sensor.Reading += (mrand.Float64() - 0.5) * fanFlux
				sensor.Reading = math.Round(sensor.Reading)
			}
		}
		s.mu.Unlock()
	}
}

func (s *SensorStore) GetAll() []*Sensor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Sensor, 0, len(s.sensors))
	for _, sensor := range s.sensors {
		result = append(result, sensor)
	}
	return result
}

func (s *SensorStore) Get(id string) *Sensor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sensors[id]
}
