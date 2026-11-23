package repository

import (
	"database/sql"
	"fmt"
	"netops-sanitizer/internal/domain"
	"time"
)

func calculateAverage(db *sql.DB, deviceID string, cutoff time.Time) ([]domain.DeviceAverage, error) {
	query := `
			SELECT 
				r.device_id,
				DATE_FORMAT(r.send_at, '%Y-%m-%d %H:00:00') AS period_start,
				AVG(r.mem_usage_percent) AS mem_usage_percent,
				AVG(r.cpu_usage_percent) AS cpu_usage_percent,
				d.mountpoint,
				AVG(d.usage_percent) AS disk_usage_percent
			FROM report r
			JOIN netops.disk d ON r.id = d.report_id
			WHERE r.device_id = ? 
			  AND r.send_at < ?
			GROUP BY r.device_id, period_start, d.mountpoint
			ORDER BY period_start`

	rows, err := db.Query(query, deviceID, cutoff)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la récupération des données de (%s): %w", deviceID, err)
	}
	defer rows.Close()

	averagesByPeriod := make(map[string]*domain.DeviceAverage)
	var orderedPeriods []string

	for rows.Next() {
		var rowDeviceID string
		var periodStart string
		var memUsagePercent float64
		var cpuUsagePercent float64
		var mountPoint string
		var diskUsagePercent float64

		err := rows.Scan(&rowDeviceID, &periodStart, &memUsagePercent, &cpuUsagePercent, &mountPoint, &diskUsagePercent)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne: %w", err)
		}

		avg, exists := averagesByPeriod[periodStart]
		if !exists {
			avg = &domain.DeviceAverage{
				DeviceID:        rowDeviceID,
				PeriodStart:     periodStart,
				MemUsagePercent: memUsagePercent,
				CpuUsagePercent: cpuUsagePercent,
			}
			averagesByPeriod[periodStart] = avg
			orderedPeriods = append(orderedPeriods, periodStart)
		}

		avg.Disks = append(avg.Disks, domain.DeviceDisksAverage{
			DeviceID:     rowDeviceID,
			MountPoint:   mountPoint,
			UsagePercent: diskUsagePercent,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de la lecture des lignes de la machine (%s): %w", deviceID, err)
	}

	results := make([]domain.DeviceAverage, 0, len(orderedPeriods))
	for _, period := range orderedPeriods {
		results = append(results, *averagesByPeriod[period])
	}

	return results, nil
}

func CleanNetops(db *sql.DB) error {
	cutoff := time.Now().UTC().Truncate(time.Hour)
	averages, err := calculateAverage(db, "98b61ed0-dad0-4ae6-8b04-a85d11620e93", cutoff)
	if err != nil {
		return fmt.Errorf("erreur lors du nettoyage de la base! %w", err)
	}

	for _, avg := range averages {
		fmt.Printf("Machine: %s | Période: %s | CPU: %.2f%% | RAM: %.2f%%\n",
			avg.DeviceID,
			avg.PeriodStart,
			avg.CpuUsagePercent,
			avg.MemUsagePercent,
		)

		for _, disk := range avg.Disks {
			fmt.Printf("  └─ Disque [%s] : %.2f%%\n",
				disk.MountPoint,
				disk.UsagePercent,
			)
		}
	}

	return nil
}
