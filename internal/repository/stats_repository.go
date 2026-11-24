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

func getDevicesID(db *sql.DB) ([]string, error) {
	query := `SELECT id FROM device`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la récupération de liste des machines: %w", err)
	}
	defer rows.Close()

	var devicesID []string
	for rows.Next() {
		var deviceID string
		err := rows.Scan(&deviceID)
		if err != nil {
			return nil, fmt.Errorf("erreu lors du scan d'un device id: %w", err)
		}

		devicesID = append(devicesID, deviceID)
	}

	return devicesID, nil
}

func insertAverageDevice(tx *sql.Tx, deviceAverage domain.DeviceAverage) error {
	var query string = `INSERT INTO device_average (device_id, period_start, mem_usage_percent, cpu_usage_percent) VALUES (?,?,?,?);`
	result, err := tx.Exec(query, deviceAverage.DeviceID, deviceAverage.PeriodStart, deviceAverage.MemUsagePercent, deviceAverage.CpuUsagePercent)
	if err != nil {
		return fmt.Errorf("erreur lors de l'insertion de la moyenne de (%s) sur la période (%s): %w", deviceAverage.DeviceID, deviceAverage.PeriodStart, err)
	}

	averageID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("erreur lors de la récupération de l'Id: %w", err)
	}

	query = `INSERT INTO device_disk_average (device_average_id, mountpoint, usage_percent) VALUES (?,?,?);`

	for _, disk := range deviceAverage.Disks {
		_, err = tx.Exec(query, averageID, disk.MountPoint, disk.UsagePercent)
		if err != nil {
			return fmt.Errorf("erreur lors de l'insertion de la moyenne du disque (%s) de (%s): %w", disk.MountPoint, disk.DeviceID, err)
		}
	}

	return nil
}

func deleteReports(tx *sql.Tx, deviceID string, cutoff time.Time) error {
	query := `DELETE FROM report WHERE device_id = ? AND send_at < ?`

	_, err := tx.Exec(query, deviceID, cutoff)
	if err != nil {
		return fmt.Errorf("erreur suppression reports de (%s): %w", deviceID, err)
	}

	return nil
}

func CleanNetops(db *sql.DB) error {
	cutoff := time.Now().UTC().Truncate(time.Hour)

	devicesID, err := getDevicesID(db)
	if err != nil {
		return fmt.Errorf("erreur lors de la récupération des machines id: %w", err)
	}

	for _, id := range devicesID {
		averages, err := calculateAverage(db, id, cutoff)
		if err != nil {
			return fmt.Errorf("erreur lors du nettoyage de la base! %w", err)
		}

		if len(averages) == 0 {
			continue
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("erreur création transaction: %w", err)
		}
		defer tx.Rollback()

		for _, avg := range averages {
			if err := insertAverageDevice(tx, avg); err != nil {
				return fmt.Errorf("erreur lors de l'insertion d'une moyenne: %w", err)
			}
		}

		if err := deleteReports(tx, id, cutoff); err != nil {
			return fmt.Errorf("erreur lors du commit: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("erreur lors du commit: %w", err)
		}

		fmt.Printf("Les reports de la machine (%s) ont été moyenner pour une période d'une heure à partir de (%s).\n", id, cutoff)
	}

	return nil
}
