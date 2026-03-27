'use client';

import { ProgressBar } from './ui';

export function TechnicalBento() {
  return (
    <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
      
      {/* Solar Hardware Image Card - 2 columns wide */}
      <div className="md:col-span-2 relative bg-surface-container-high border-2 border-black hard-shadow overflow-hidden h-64 md:h-auto">
        {/* Placeholder for image */}
        <div className="absolute inset-0 bg-gradient-to-br from-surface-dim to-surface-container-high">
          <div className="absolute inset-0 flex items-center justify-center">
            <span className="material-symbols-outlined text-on-surface-variant text-8xl opacity-20">
              solar_power
            </span>
          </div>
        </div>
        
        {/* Dark Overlay with Gradient */}
        <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent" />
        
        {/* Text Overlay */}
        <div className="absolute bottom-0 left-0 right-0 p-6">
          <p className="font-label text-xs font-bold text-primary-container uppercase tracking-widest mb-2">
            Hardware Specification
          </p>
          <h4 className="font-headline font-black text-2xl text-on-surface uppercase tracking-tight">
            Solar Panel Array
          </h4>
          <p className="font-body text-sm text-on-surface-variant mt-2">
            High-efficiency monocrystalline modules with 25-year warranty
          </p>
        </div>
      </div>

      {/* Grid Stability Card */}
      <div className="bg-surface-container-high border-2 border-[#00daf3] shadow-[4px_4px_0px_0px_#00daf3] p-6 hover:border-[#00e8ff] transition-colors">
        <div className="flex items-center justify-between mb-4">
          <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
            Grid Stability
          </span>
          <span className="material-symbols-outlined text-[#00daf3] text-3xl">
            power
          </span>
        </div>
        
        <p className="font-headline font-black text-4xl text-[#00daf3] mb-4">
          98.7%
        </p>
        
        <div className="space-y-3">
          <div>
            <div className="flex items-center justify-between mb-1">
              <span className="font-label text-xs text-on-surface-variant uppercase">
                Voltage
              </span>
              <span className="font-headline text-xs text-[#00daf3] font-bold">
                240V
              </span>
            </div>
            <ProgressBar value={100} color="tertiary" height="sm" />
          </div>
          
          <div>
            <div className="flex items-center justify-between mb-1">
              <span className="font-label text-xs text-on-surface-variant uppercase">
                Frequency
              </span>
              <span className="font-headline text-xs text-[#00daf3] font-bold">
                60Hz
              </span>
            </div>
            <ProgressBar value={100} color="tertiary" height="sm" />
          </div>
        </div>
      </div>

      {/* System Health Grade Card */}
      <div className="bg-surface-container-high border-2 border-primary-container hard-shadow-primary p-6 hover:border-primary-fixed transition-colors">
        <div className="flex items-center justify-between mb-4">
          <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
            System Health
          </span>
          <span className="material-symbols-outlined text-primary-container text-3xl">
            health_and_safety
          </span>
        </div>
        
        {/* Circular Badge */}
        <div className="flex items-center justify-center my-6">
          <div className="relative w-32 h-32 flex items-center justify-center">
            {/* Circle Background */}
            <div className="absolute inset-0 rounded-full border-8 border-surface-container-lowest" />
            {/* Circle Progress */}
            <div 
              className="absolute inset-0 rounded-full border-8 border-primary-container"
              style={{
                clipPath: 'polygon(50% 50%, 50% 0%, 100% 0%, 100% 100%, 0% 100%, 0% 0%, 50% 0%)',
                transform: 'rotate(-90deg)'
              }}
            />
            {/* Grade */}
            <div className="relative z-10 text-center">
              <p className="font-headline font-black text-5xl text-primary-container">
                A+
              </p>
            </div>
          </div>
        </div>
        
        <p className="font-body text-xs text-on-surface-variant text-center">
          Excellent operational status
        </p>
      </div>

      {/* Performance Metrics Card */}
      <div className="md:col-span-2 bg-surface-container-high border-2 border-secondary-container hard-shadow p-6">
        <h4 className="font-headline font-black text-lg text-on-surface uppercase tracking-tight mb-4">
          Performance Metrics
        </h4>
        
        <div className="grid grid-cols-2 gap-4">
          <div>
            <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
              Efficiency
            </p>
            <p className="font-headline font-black text-2xl text-secondary-container">
              94.2%
            </p>
          </div>
          
          <div>
            <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
              Uptime
            </p>
            <p className="font-headline font-black text-2xl text-secondary-container">
              99.8%
            </p>
          </div>
          
          <div>
            <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
              Load Factor
            </p>
            <p className="font-headline font-black text-2xl text-secondary-container">
              87.5%
            </p>
          </div>
          
          <div>
            <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
              Peak Output
            </p>
            <p className="font-headline font-black text-2xl text-secondary-container">
              1.8MW
            </p>
          </div>
        </div>
      </div>

      {/* Maintenance Schedule Card */}
      <div className="md:col-span-2 bg-surface-container-high border-2 border-black hard-shadow p-6">
        <h4 className="font-headline font-black text-lg text-on-surface uppercase tracking-tight mb-4">
          Maintenance Schedule
        </h4>
        
        <div className="space-y-3">
          <div className="flex items-center justify-between p-3 bg-surface-container-lowest border-2 border-outline">
            <div>
              <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                Next Inspection
              </p>
              <p className="font-headline text-sm text-on-surface font-bold">
                March 15, 2024
              </p>
            </div>
            <span className="material-symbols-outlined text-primary-container text-2xl">
              event
            </span>
          </div>
          
          <div className="flex items-center justify-between p-3 bg-surface-container-lowest border-2 border-outline">
            <div>
              <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                Last Service
              </p>
              <p className="font-headline text-sm text-on-surface font-bold">
                January 10, 2024
              </p>
            </div>
            <span className="material-symbols-outlined text-[#00daf3] text-2xl">
              check_circle
            </span>
          </div>
        </div>
      </div>

    </div>
  );
}
