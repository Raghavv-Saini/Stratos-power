'use client';

import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';

interface ComparisonChartProps {
  data?: Array<{
    month: string;
    solar: number;
    wind: number;
  }>;
}

const defaultData = [
  { month: 'Jan', solar: 450, wind: 420 },
  { month: 'Feb', solar: 520, wind: 380 },
  { month: 'Mar', solar: 680, wind: 350 },
  { month: 'Apr', solar: 750, wind: 320 },
  { month: 'May', solar: 820, wind: 290 },
  { month: 'Jun', solar: 890, wind: 270 },
  { month: 'Jul', solar: 920, wind: 260 },
  { month: 'Aug', solar: 880, wind: 280 },
  { month: 'Sep', solar: 760, wind: 310 },
  { month: 'Oct', solar: 620, wind: 360 },
  { month: 'Nov', solar: 480, wind: 400 },
  { month: 'Dec', solar: 420, wind: 440 },
];

export function ComparisonChart({ data = defaultData }: ComparisonChartProps) {
  return (
    <div className="bg-surface-dim border-4 border-on-surface-variant p-6">
      
      {/* Header */}
      <div className="mb-6">
        <h3 className="font-headline font-black text-2xl text-on-surface uppercase tracking-tight mb-2">
          Generation Comparison
        </h3>
        <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
          Units: Megawatt Hours (MWh) per period
        </p>
      </div>

      {/* Legend */}
      <div className="flex items-center gap-6 mb-6">
        <div className="flex items-center gap-2">
          <div className="w-4 h-4 bg-[#c3f400] border-2 border-black" />
          <span className="font-label text-sm font-bold text-on-surface uppercase">
            Solar
          </span>
        </div>
        <div className="flex items-center gap-2">
          <div className="w-4 h-4 bg-[#00daf3] border-2 border-black" />
          <span className="font-label text-sm font-bold text-on-surface uppercase">
            Wind
          </span>
        </div>
      </div>

      {/* Chart */}
      <ResponsiveContainer width="100%" height={400}>
        <BarChart data={data} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="#84967e" opacity={0.3} />
          <XAxis 
            dataKey="month" 
            stroke="#b9ccb2"
            style={{ 
              fontSize: '12px', 
              fontFamily: 'Space Grotesk, sans-serif',
              fontWeight: 'bold',
              textTransform: 'uppercase'
            }}
          />
          <YAxis 
            stroke="#b9ccb2"
            style={{ 
              fontSize: '12px', 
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
              textTransform: 'uppercase',
              fontSize: '12px'
            }}
            itemStyle={{
              color: '#e5e2e1',
              fontSize: '14px'
            }}
          />
          <Bar 
            dataKey="solar" 
            fill="#c3f400" 
            stroke="#000" 
            strokeWidth={2}
            radius={[0, 0, 0, 0]}
          />
          <Bar 
            dataKey="wind" 
            fill="#00daf3" 
            stroke="#000" 
            strokeWidth={2}
            radius={[0, 0, 0, 0]}
          />
        </BarChart>
      </ResponsiveContainer>

    </div>
  );
}
