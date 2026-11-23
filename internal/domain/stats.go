package domain

type DeviceAverage struct {
	DeviceID        string
	PeriodStart     string
	MemUsagePercent float64
	CpuUsagePercent float64
	Disks           []DeviceDisksAverage
}

type DeviceDisksAverage struct {
	DeviceID     string
	MountPoint   string
	UsagePercent float64
}
