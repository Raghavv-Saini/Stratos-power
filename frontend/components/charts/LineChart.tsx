'use client';

import { LineChart as RechartsLineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Area, AreaChart } from 'recharts';

interface LineChartProps {
  title: string;
  currentValue: string;
  unit: string;
  color: 'primary' | 'secondary' | 'tertiary';
  data?: Array<{
    time: string;
    value: number;
  }>;
}

const defaultSolarData = [
  { time: '06:00', value: 120 },
  { time: '07:00', value: 280 },
  { time: '08:00', value: 450 },
  { time: '09:00', value: 620 },
  { time: '10:00', value: 750 },
  { time: '11:00', value: 820 },
  { time: '12:00', value: 842 },
  { time: '13:00', value: 830 },
  { time: '14:00', value: 780 },
  { time: '15:00', value: 680 },
  { time: '16:00', value: 520 },
  { time: '17:00', value: 340 },
  { time: '18:00', value: 150 },
];

const defaultWindData = [
  { time: '06:00', value: 12.5 },
  { time: '07:00', value: 13.2 },
  { time: '08:00', value: 14.8 },
  { time: '09:00', value: 16.3 },
  { time: '10:00', value: 17.5 },
  { time: '11:00', value: 18.2 },
  { time: '12:00', value: 18.5 },
  { time: '13:00', value: 17.8 },
  { time: '14:00', value: 16.9 },
  { time: '15:00', value: 15.4 },
  { time: '16:00', value: 14.1 },
  { time: '17:00', value: 13.3 },
  { time: '18:00', value: 12.8 },
];

export function LineChart({ title, currentValue, unit, color, data }: LineChartProps) {
  const chartData = data || (color === 'secondary' ? defaultSolarData : defaultWindData);
  
  const colorConfig = {
    primary: {
      line: '#00ff41',
      gradient: ['#00ff41', 'transparent'],
      accent: 'text-primary-container',
    },
    secondary: {
      line: '#c3f400',
      gradient: ['#c3f400', 'transparent'],
      accent: 'text-secondary-container',
    },
    tertiary: {
      line: '#00daf3',
      gradient: ['#00daf3', 'transparent'],
      accent: 'text-[#00daf3]',
    },
  };

  const config = colorConfig[color];

  return (
    <div className="bg-surface-container-high border-2 border-black hard-shadow p-6">
      
      {/* Header */}
      <div className="mb-6">
        <h3 className={`font-headline font-black text-2xl ${config.accent} uppercase tracking-tight mb-2`}>
          {title}
        </h3>
        <div className="flex items-baseline gap-2">
          <span className={`font-headline font-black text-5xl ${config.accent} italic`}>
            {currentValue}
          </span>
          <span className={`font-label text-xl font-bold ${config.accent}`}>
            {unit}
          </span>
        </div>
        <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mt-2">
          Real-time monitoring
        </p>
      </div>

      {/* Chart */}
      <ResponsiveContainer width="100%" height={300}>
        <AreaChart data={chartData} margin={{ top: 10, right: 10, left: 0, bottom: 0 }}>
          <defs>
            <linearGradient id={`gradient-${color}`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor={config.line} stopOpacity={0.3}/>
              <stop offset="95%" stopColor={config.line} stopOpacity={0}/>
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="#84967e" opacity={0.2} />
          <XAxis 
            dataKey="time" 
            stroke="#b9ccb2"
            style={{ 
              fontSize: '11px', 
              fontFamily: 'Space Grotesk, sans-serif',
              fontWeight: 'bold'
            }}
          />
          <YAxis 
            stroke="#b9ccb2"
            style={{ 
              fontSize: '11px', 
              fontFamily: 'Space Grotesk, sans-serif',
              fontWeight: 'bold'
            }}
          />
          <Tooltip 
            contentStyle={{
              backgroundColor: '#353534',
              border: '2px solid #000',
              borderRadius: '0',
              boxShadow: '4px 4px 0px 0px #000',
              fontFamily: 'Inter, sans-serif',
              fontWeight: 'bold'
            }}
            labelStyle={{
              color: '#e5e2e1',
              fontFamily: 'Space Grotesk, sans-serif',
              fontSize: '12px'
            }}
          />
          <Area 
            type="monotone" 
            dataKey="value" 
            stroke={config.line} 
            strokeWidth={3}
            fill={`url(#gradient-${color})`}
            dot={false}
          />
        </AreaChart>
      </ResponsiveContainer>

    </div>
  );
}
