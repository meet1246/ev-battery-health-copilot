// Telemetry data types mirroring the Go backend models.

export interface TelemetryRecord {
  timestamp: string
  soc: number
  battery_temp: number
  voltage: number
  current: number
  charging_power: number
  outside_temp: number
  mileage: number
  charger_type: string
}

export interface ValidationError {
  row: number
  field: string
  message: string
}
