import Link from 'next/link';

export function Footer() {
  const currentYear = new Date().getFullYear();

  const footerLinks = [
    { href: '/about', label: 'About' },
    { href: '/privacy', label: 'Privacy' },
    { href: '/terms', label: 'Terms' },
    { href: '/contact', label: 'Contact' },
  ];

  return (
    <footer className="hidden md:block bg-surface-container border-t-2 border-outline mt-auto">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="flex flex-col md:flex-row items-center justify-between gap-4">
          
          {/* Branding */}
          <div className="text-center md:text-left">
            <p className="font-headline font-black text-primary-container italic tracking-tight">
              STRATOS POWER // KINETIC UTILITY
            </p>
            <p className="font-label text-xs text-on-surface-variant mt-1">
              © {currentYear} Stratos Power. All rights reserved.
            </p>
          </div>

          {/* Links */}
          <div className="flex items-center space-x-6">
            {footerLinks.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className="font-label text-sm font-bold text-on-surface-variant hover:text-primary-container transition-colors duration-200 uppercase tracking-wider"
              >
                {link.label}
              </Link>
            ))}
          </div>
        </div>
      </div>
    </footer>
  );
}
