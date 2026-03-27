'use client';

import { Badge } from './ui';

interface RecommendationCardProps {
  type: 'solar' | 'wind' | 'hybrid' | 'not-recommended';
  efficiency?: number;
  confidence?: number;
  reasoning?: string;
}

export function RecommendationCard({ 
  type, 
  efficiency = 98.4, 
  confidence = 95,
  reasoning = 'Based on current solar irradiance and wind patterns, this location is optimal for renewable energy generation.'
}: RecommendationCardProps) {
  
  const config = {
    solar: {
      title: 'Solar Only',
      borderColor: 'border-secondary-container',
      shadowClass: 'shadow-[4px_4px_0px_0px_#c3f400]',
      icon: 'wb_sunny',
      iconColor: 'text-secondary-container',
      bgIcon: 'text-secondary-container/10',
    },
    wind: {
      title: 'Wind Only',
      borderColor: 'border-[#00daf3]',
      shadowClass: 'shadow-[4px_4px_0px_0px_#00daf3]',
      icon: 'air',
      iconColor: 'text-[#00daf3]',
      bgIcon: 'text-[#00daf3]/10',
    },
    hybrid: {
      title: 'Hybrid System',
      borderColor: 'border-primary-container',
      shadowClass: 'shadow-[4px_4px_0px_0px_#00ff41]',
      icon: 'bolt',
      iconColor: 'text-primary-container',
      bgIcon: 'text-primary-container/10',
    },
    'not-recommended': {
      title: 'Not Recommended',
      borderColor: 'border-error',
      shadowClass: 'shadow-[4px_4px_0px_0px_#ffb4ab]',
      icon: 'warning',
      iconColor: 'text-error',
      bgIcon: 'text-error/10',
    },
  };

  const current = config[type];

  return (
    <div className={`relative bg-surface-container-high border-4 ${current.borderColor} ${current.shadowClass} p-8 overflow-hidden`}>
      
      {/* Background Icon Watermark */}
      <div className="absolute -right-12 -bottom-12 opacity-5">
        <span className={`material-symbols-outlined ${current.bgIcon}`} style={{ fontSize: '240px', fontVariationSettings: "'FILL' 1" }}>
          {current.icon}
        </span>
      </div>

      {/* Content */}
      <div className="relative z-10">
        
        {/* Header */}
        <div className="flex items-start justify-between mb-6">
          <div>
            <p className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest mb-2">
              Recommendation
            </p>
            <h2 className={`font-headline font-black text-4xl ${current.iconColor} uppercase tracking-tight`}>
              {current.title}
            </h2>
          </div>
          
          <span className={`material-symbols-outlined ${current.iconColor} text-6xl`} style={{ fontVariationSettings: "'FILL' 1" }}>
            {current.icon}
          </span>
        </div>

        {/* Badges */}
        <div className="flex flex-wrap gap-3 mb-6">
          <Badge variant="active">
            Efficiency: {efficiency}%
          </Badge>
          <Badge variant="nominal">
            Confidence: {confidence}%
          </Badge>
        </div>

        {/* Reasoning */}
        <p className="font-body text-on-surface-variant leading-relaxed">
          {reasoning}
        </p>

        {/* Confidence Level Indicator */}
        <div className="mt-6 pt-6 border-t-2 border-outline">
          <div className="flex items-center justify-between mb-2">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-wider">
              Confidence Level
            </span>
            <span className={`font-headline text-sm ${current.iconColor} font-bold`}>
              {confidence}%
            </span>
          </div>
          <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
            <div 
              className={`h-full ${current.borderColor.replace('border-', 'bg-')} transition-all duration-500`}
              style={{ width: `${confidence}%` }}
            />
          </div>
        </div>

      </div>
    </div>
  );
}
