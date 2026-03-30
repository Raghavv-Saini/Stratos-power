'use client';

import { useState } from 'react';
import { Input, Button } from './ui';

interface ROICalculatorProps {
  onCalculate?: (data: ROIData) => void;
  monthlyOutput?: number; // kWh - total monthly energy output
}

interface ROIData {
  installationCost: number;
  electricityRate: number;
}

export function ROICalculator({ onCalculate, monthlyOutput: propMonthlyOutput }: ROICalculatorProps) {
  const [data, setData] = useState<ROIData>({
    installationCost: 15000,
    electricityRate: 0.12,
  });

  // Use prop value if provided, otherwise use default
  const monthlyOutput = propMonthlyOutput || 500; // kWh
  const annualSavings = monthlyOutput * 12 * data.electricityRate;
  const paybackPeriod = data.installationCost / annualSavings;
  const monthlySavings = annualSavings / 12;
  const lifetimeSavings = annualSavings * 25; // 25 year lifespan

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onCalculate?.(data);
  };

  return (
    <div className="space-y-6">
      
      {/* Input Section */}
      <div className="bg-surface-container-high border-2 border-black hard-shadow p-6">
        <h3 className="font-headline font-black text-xl text-on-surface uppercase tracking-tight mb-6">
          ROI Calculator
        </h3>
        
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Input
              label="Installation Cost"
              type="number"
              value={data.installationCost}
              onChange={(e) => setData({ ...data, installationCost: parseFloat(e.target.value) || 0 })}
              unit="$"
              placeholder="15000"
            />
            
            <Input
              label="Electricity Rate"
              type="number"
              step="0.01"
              value={data.electricityRate}
              onChange={(e) => setData({ ...data, electricityRate: parseFloat(e.target.value) || 0 })}
              unit="$/kWh"
              placeholder="0.12"
            />
          </div>

          <Button type="submit" variant="primary" className="w-full flex items-center justify-center gap-2">
            <span className="material-symbols-outlined">calculate</span>
            Recalculate Projections
          </Button>
        </form>
      </div>

      {/* ROI Metric Cards - 2x2 Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        
        {/* System Payback */}
        <div className="bg-surface-container-high border-2 border-primary-container hard-shadow-primary p-6 hover:border-primary-fixed transition-colors">
          <div className="flex items-center justify-between mb-4">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
              System Payback
            </span>
            <span className="material-symbols-outlined text-primary-container text-3xl">
              schedule
            </span>
          </div>
          <p className="font-headline font-black text-5xl text-primary-container mb-2">
            {paybackPeriod.toFixed(1)}
          </p>
          <p className="font-label text-lg font-bold text-primary-container">
            Years
          </p>
          
          {/* Triangle Decoration */}
          <div className="mt-4 pt-4 border-t-2 border-outline">
            <p className="font-body text-xs text-on-surface-variant">
              Break-even point for initial investment
            </p>
          </div>
        </div>

        {/* Lifetime Savings */}
        <div className="bg-surface-container-high border-2 border-[#00daf3] shadow-[4px_4px_0px_0px_#00daf3] p-6 hover:border-[#00e8ff] transition-colors">
          <div className="flex items-center justify-between mb-4">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
              Lifetime Savings
            </span>
            <span className="material-symbols-outlined text-[#00daf3] text-3xl">
              savings
            </span>
          </div>
          <p className="font-headline font-black text-5xl text-[#00daf3] mb-2">
            ${(lifetimeSavings / 1000).toFixed(0)}k
          </p>
          <p className="font-label text-lg font-bold text-[#00daf3]">
            Over 25 Years
          </p>
          
          <div className="mt-4 pt-4 border-t-2 border-outline">
            <p className="font-body text-xs text-on-surface-variant">
              Total savings over system lifespan
            </p>
          </div>
        </div>

        {/* Monthly Savings */}
        <div className="bg-surface-container-high border-2 border-secondary-container hard-shadow p-6 hover:border-secondary-fixed transition-colors">
          <div className="flex items-center justify-between mb-4">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
              Monthly Savings
            </span>
            <span className="material-symbols-outlined text-secondary-container text-3xl">
              trending_up
            </span>
          </div>
          <p className="font-headline font-black text-5xl text-secondary-container mb-2">
            ${monthlySavings.toFixed(2)}
          </p>
          <p className="font-label text-lg font-bold text-secondary-container">
            Per Month
          </p>
          
          <div className="mt-4 pt-4 border-t-2 border-outline">
            <p className="font-body text-xs text-on-surface-variant">
              Average monthly electricity savings
            </p>
          </div>
        </div>

        {/* Annual Savings */}
        <div className="bg-surface-container-high border-2 border-black hard-shadow p-6 hover:border-primary-container transition-colors">
          <div className="flex items-center justify-between mb-4">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
              Annual Savings
            </span>
            <span className="material-symbols-outlined text-primary-container text-3xl">
              calendar_month
            </span>
          </div>
          <p className="font-headline font-black text-5xl text-primary-container mb-2">
            ${annualSavings.toFixed(0)}
          </p>
          <p className="font-label text-lg font-bold text-primary-container">
            Per Year
          </p>
          
          <div className="mt-4 pt-4 border-t-2 border-outline">
            <p className="font-body text-xs text-on-surface-variant">
              Total yearly electricity savings
            </p>
          </div>
        </div>

      </div>

      {/* Environmental Impact Banner */}
      <div className="bg-surface-container-high border-2 border-primary-container hard-shadow-primary p-6">
        <div className="flex items-center gap-4">
          <span className="material-symbols-outlined text-primary-container text-5xl" style={{ fontVariationSettings: "'FILL' 1" }}>
            eco
          </span>
          <div className="flex-1">
            <h4 className="font-headline font-black text-xl text-primary-container uppercase tracking-tight mb-2">
              Environmental Impact
            </h4>
            <p className="font-body text-on-surface-variant">
              Over 25 years, this system will offset approximately <span className="font-bold text-primary-container">126,000 kg</span> of CO₂ emissions, 
              equivalent to planting <span className="font-bold text-primary-container">1,560 trees</span>.
            </p>
          </div>
        </div>
      </div>

    </div>
  );
}
