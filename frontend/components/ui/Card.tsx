import React from 'react';

interface CardProps {
  variant?: 'standard' | 'highlighted' | 'metric';
  borderColor?: 'primary' | 'cyan' | 'secondary' | 'black';
  children: React.ReactNode;
  className?: string;
  header?: React.ReactNode;
  footer?: React.ReactNode;
}

export function Card({ 
  variant = 'standard',
  borderColor = 'black',
  children,
  className = '',
  header,
  footer,
}: CardProps) {
  const baseClasses = 'bg-surface-container-high border-2 transition-all duration-300';
  
  const borderColorClasses = {
    primary: 'border-primary-container hover:border-primary-fixed',
    cyan: 'border-[#00daf3] hover:border-[#00e8ff]',
    secondary: 'border-secondary-container hover:border-secondary-fixed',
    black: 'border-black',
  };

  const shadowClasses = {
    standard: 'hard-shadow',
    highlighted: borderColor === 'primary' ? 'hard-shadow-primary' : 'hard-shadow',
    metric: 'hard-shadow',
  };

  return (
    <div className={`${baseClasses} ${borderColorClasses[borderColor]} ${shadowClasses[variant]} ${className}`}>
      {header && (
        <div className="border-b-2 border-black px-6 py-4">
          {header}
        </div>
      )}
      <div className="p-6">
        {children}
      </div>
      {footer && (
        <div className="border-t-2 border-black px-6 py-4">
          {footer}
        </div>
      )}
    </div>
  );
}
