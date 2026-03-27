import React from 'react';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'icon';
  children: React.ReactNode;
}

export function Button({ 
  variant = 'primary', 
  children, 
  className = '', 
  disabled = false,
  ...props 
}: ButtonProps) {
  const baseClasses = 'font-headline font-black uppercase tracking-tighter transition-all duration-150';
  
  const variantClasses = {
    primary: 'bg-primary-container text-black px-4 py-2 border-2 border-black hard-shadow active-press disabled:opacity-50 disabled:cursor-not-allowed',
    secondary: 'bg-secondary-container text-black px-4 py-2 border-2 border-black hard-shadow active-press disabled:opacity-50 disabled:cursor-not-allowed',
    icon: 'text-on-surface hover:bg-primary-container hover:text-black p-2 transition-colors duration-200',
  };

  return (
    <button 
      className={`${baseClasses} ${variantClasses[variant]} ${className}`}
      disabled={disabled}
      {...props}
    >
      {children}
    </button>
  );
}
