package domain

// Alerts are the limits above which Serverus notifies about a connected
// server, in percent (temperature in °C). Zero turns one off.
type Alerts struct {
	Enabled     bool    `json:"enabled"`
	CPU         float64 `json:"cpu"`
	Memory      float64 `json:"memory"`
	Disk        float64 `json:"disk"`
	Temperature float64 `json:"temperature"`
}

// DefaultAlerts are on, at limits that mean something needs a look.
func DefaultAlerts() Alerts {
	return Alerts{Enabled: true, CPU: 90, Memory: 90, Disk: 90, Temperature: 80}
}
