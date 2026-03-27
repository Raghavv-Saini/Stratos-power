import React from 'react';

interface ProgressBarProps {
  value: number; // 0-100
  color?: 'primary' | 'secondary' | 'tertiary';
  showPercentage?: boolean;
  height?: 'sm' | 'md' | 'lg';
  className?: string;
  animated?: boolean;
}

export function ProgressBar({ 
  value,
  color = 'primary',
  showPercentage = false,
  height = 'md',
  className = '',
  animated = true,
}: ProgressBarProps) {
  const clampedValue = Math.min(Math.max(value, 0), 100);
  
  const colorClasses = {
    primary: 'bg-primary-container',
    secondary: 'bg-secondary-container',
    tertiary: 'bg-[#00daf3]',
  };

  const heightClasses = {
    sm: 'h-1',
    md: 'h-2',
    lg: 'h-3',
  };

  return (
    <div className={`w-full ${className}`}>
      <div className={`w-full bg-surface-container-lowest border-2 border-outline overflow-hidden ${heightClasses[height]}`}>
        <div 
          className={`${colorClasses[color]} h-full ${animated ? 'transition-all duration-500 ease-out' : ''}`}
          style={{ width: `${clampedValue}%` }}
        />
      </div>
      {showPercentage && (
        <div className="mt-1 text-right">
          <span className="font-label text-xs font-bold text-on-surface-variant">
            {clampedValue.toFixed(0)}%
          </span>
        </div>
      )}
    </div>
  );
}
