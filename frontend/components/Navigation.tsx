'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Button } from './ui';

export function Navigation() {
  const pathname = usePathname();

  const navLinks = [
    { href: '/', label: 'Dashboard' },
    { href: '/results', label: 'Results' },
    { href: '/analysis', label: 'Analysis' },
    { href: '/forecast', label: 'Forecast' },
  ];

  const isActive = (href: string) => {
    if (href === '/') return pathname === '/';
    return pathname.startsWith(href);
  };

  return (
    <nav className="sticky top-0 z-50 bg-[#131313] border-b-2 border-primary-container hard-shadow-primary">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          
          {/* Logo */}
          <div className="flex-shrink-0">
            <Link href="/" className="flex items-center">
              <span className="font-headline font-black text-2xl text-primary-container italic tracking-tight">
                STRATOS POWER
              </span>
            </Link>
          </div>

          {/* Desktop Navigation Links */}
          <div className="hidden md:flex items-center space-x-1">
            {navLinks.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className={`
                  px-4 py-2 font-label text-sm font-bold uppercase tracking-wider
                  transition-all duration-200
                  ${isActive(link.href)
                    ? 'text-primary-container border-b-2 border-primary-container'
                    : 'text-[#00daf3] hover:text-primary-container'
                  }
                `}
              >
                {link.label}
              </Link>
            ))}
          </div>

          {/* Right Side Actions */}
          <div className="flex items-center space-x-2">
            <Button variant="icon" className="hidden md:inline-flex">
              <span className="material-symbols-outlined">notifications</span>
            </Button>
            <Button variant="icon" className="hidden md:inline-flex">
              <span className="material-symbols-outlined">settings</span>
            </Button>
            <Button variant="primary" className="hidden md:inline-flex">
              Connect Grid
            </Button>
            
            {/* Mobile: Show only icons */}
            <div className="flex md:hidden items-center space-x-2">
              <Button variant="icon">
                <span className="material-symbols-outlined">notifications</span>
              </Button>
              <Button variant="icon">
                <span className="material-symbols-outlined">settings</span>
              </Button>
            </div>
          </div>
        </div>
      </div>
    </nav>
  );
}
