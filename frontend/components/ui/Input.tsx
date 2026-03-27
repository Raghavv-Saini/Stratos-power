import React from 'react';

interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  success?: boolean;
  unit?: string;
}

export function Input({ 
  label, 
  error,
  success,
  unit,
  className = '', 
  ...props 
}: InputProps) {
  const baseClasses = 'w-full bg-surface-container-lowest border-2 text-primary-container font-headline font-bold px-3 py-2 transition-colors duration-200';
  
  const stateClasses = error 
    ? 'border-error focus:border-error focus:ring-0' 
    : success
    ? 'border-primary-container focus:border-primary-fixed focus:ring-0'
    : 'border-outline focus:border-primary-fixed focus:ring-0';

  return (
    <div className="w-full">
      {label && (
        <label className="block font-label text-xs font-bold uppercase text-on-surface-variant mb-1 tracking-wider">
          {label}
        </label>
      )}
      <div className="relative">
        <input
          className={`${baseClasses} ${stateClasses} ${unit ? 'pr-12' : ''} ${className}`}
          {...props}
        />
        {unit && (
          <span className="absolute right-3 top-1/2 -translate-y-1/2 font-label text-sm font-bold text-on-surface-variant">
            {unit}
          </span>
        )}
      </div>
      {error && (
        <p className="mt-1 text-xs font-label text-error">
          {error}
        </p>
      )}
    </div>
  );
}
