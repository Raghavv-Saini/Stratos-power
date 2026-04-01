import React from 'react';

interface BadgeProps {
  variant?: 'live' | 'active' | 'nominal' | 'warning' | 'error';
  children: React.ReactNode;
  className?: string;
  animated?: boolean;
}

export function Badge({ 
  variant = 'nominal',
  children,
  className = '',
  animated = false,
}: BadgeProps) {
  const baseClasses = 'inline-flex items-center gap-1 px-2 py-1 font-label text-xs font-bold uppercase tracking-wider border-2';
  
  const variantClasses = {
    live: 'bg-primary-container text-black border-black',
    active: 'bg-primary-container text-black border-primary-container',
    nominal: 'bg-surface-container-high text-on-surface border-outline',
    warning: 'bg-secondary-container text-black border-black',
    error: 'bg-error-container text-error border-error',
  };

  const animationClass = animated && variant === 'live' ? 'pulse-glow' : '';

  return (
    <span className={`${baseClasses} ${variantClasses[variant]} ${animationClass} ${className}`}>
      {(variant === 'live' || animated) && (
        <span className="w-2 h-2 rounded-full bg-current"></span>
      )}
      {children}
    </span>
  );
}
