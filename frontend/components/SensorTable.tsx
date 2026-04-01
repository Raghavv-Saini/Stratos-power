'use client';

import { Badge } from './ui';

interface SensorData {
  id: string;
  description: string;
  value: string;
  delta: number;
  quality: string;
}

const mockSensorData: SensorData[] = [
  { id: 'SNS-001', description: 'Solar Array Voltage', value: '240.2 V', delta: 2.1, quality: 'Optimal' },
  { id: 'SNS-002', description: 'Wind Turbine RPM', value: '18.5 RPM', delta: -0.3, quality: 'Optimal' },
  { id: 'SNS-003', description: 'Grid Frequency', value: '60.0 Hz', delta: 0.0, quality: 'Optimal' },
  { id: 'SNS-004', description: 'Inverter Temperature', value: '42.8 °C', delta: 1.2, quality: 'Nominal' },
  { id: 'SNS-005', description: 'Battery State of Charge', value: '87.3 %', delta: -2.5, quality: 'Optimal' },
  { id: 'SNS-006', description: 'Ambient Temperature', value: '24.5 °C', delta: 0.8, quality: 'Optimal' },
  { id: 'SNS-007', description: 'Wind Speed', value: '18.2 m/s', delta: 3.4, quality: 'Optimal' },
  { id: 'SNS-008', description: 'Solar Irradiance', value: '842 W/m²', delta: 15.0, quality: 'Optimal' },
];

export function SensorTable() {
  return (
    <div className="bg-surface-container-high border-2 border-black hard-shadow overflow-hidden">
      
      {/* Header */}
      <div className="flex items-center justify-between p-6 border-b-2 border-black">
        <div className="flex items-center gap-3">
          <h3 className="font-headline font-black text-xl text-on-surface uppercase tracking-tight">
            Real-Time Sensor Telemetry
          </h3>
          <span className="inline-flex items-center gap-1 px-2 py-1 font-label text-xs font-bold uppercase tracking-wider border-2 bg-primary-container text-white border-primary-container pulse-glow">
            <span className="w-2 h-2 rounded-full bg-white"></span>
            Live Data
          </span>
        </div>
        <span className="material-symbols-outlined text-primary-container text-2xl">
          sensors
        </span>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead>
            <tr className="bg-surface-container-lowest border-b-2 border-black">
              <th className="px-6 py-3 text-left font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
                Sensor ID
              </th>
              <th className="px-6 py-3 text-left font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
                Description
              </th>
              <th className="px-6 py-3 text-left font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
                Value
              </th>
              <th className="px-6 py-3 text-left font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
                Delta
              </th>
              <th className="px-6 py-3 text-left font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
                Quality
              </th>
            </tr>
          </thead>
          <tbody>
            {mockSensorData.map((sensor, index) => (
              <tr 
                key={sensor.id}
                className="border-b border-outline hover:bg-surface-container transition-colors"
              >
                <td className="px-6 py-4 font-headline text-sm font-bold text-[#00daf3]">
                  {sensor.id}
                </td>
                <td className="px-6 py-4 font-body text-sm text-on-surface">
                  {sensor.description}
                </td>
                <td className="px-6 py-4 font-headline text-sm font-bold text-on-surface tabular-nums">
                  {sensor.value}
                </td>
                <td className={`px-6 py-4 font-headline text-sm font-bold tabular-nums ${
                  sensor.delta > 0 ? 'text-primary-container' : sensor.delta < 0 ? 'text-secondary-container' : 'text-on-surface-variant'
                }`}>
                  {sensor.delta > 0 ? '+' : ''}{sensor.delta.toFixed(1)}
                </td>
                <td className="px-6 py-4">
                  <span className="inline-flex items-center px-2 py-1 border-2 border-primary-container font-label text-xs font-bold text-primary-container uppercase tracking-wider">
                    {sensor.quality}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

    </div>
  );
}
