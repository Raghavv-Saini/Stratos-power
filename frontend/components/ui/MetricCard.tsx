import React from 'react';

interface MetricCardProps {
  label: string;
  value: string | number;
  unit: string;
  icon?: React.ReactNode;
  color?: 'primary' | 'secondary' | 'tertiary';
  children?: React.ReactNode;
  className?: string;
}

export function MetricCard({ 
  label, 
  value, 
  unit, 
  icon,
  color = 'primary',
  children,
  className = '',
}: MetricCardProps) {
  const colorClasses = {
    primary: 'text-primary-container',
    secondary: 'text-secondary-container',
    tertiary: 'text-[#00daf3]',
  };

  return (
    <div className={`bg-surface-container-high border-2 border-black hard-shadow p-6 flex flex-col justify-between ${className}`}>
      <div className="flex items-start justify-between mb-4">
        <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
          {label}
        </span>
        {icon && (
          <span className={`${colorClasses[color]}`}>
            {icon}
          </span>
        )}
      </div>
      
      <div className="flex items-baseline gap-2">
        <span className={`font-headline font-black text-4xl ${colorClasses[color]}`}>
          {value}
        </span>
        <span className={`font-label font-bold text-xl ${colorClasses[color]}`}>
          {unit}
        </span>
      </div>
      
      {children && (
        <div className="mt-4">
          {children}
        </div>
      )}
    </div>
  );
}
