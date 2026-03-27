'use client';

import { RecommendationCard } from '@/components/RecommendationCard';
import { ComparisonChart } from '@/components/charts/ComparisonChart';
import { ROICalculator } from '@/components/ROICalculator';
import { TechnicalBento } from '@/components/TechnicalBento';

export default function ResultsPage() {
  return (
    <div className="min-h-screen bg-background">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 space-y-12">
        
        {/* Hero Title */}
        <div className="text-center">
          <h1 className="font-headline font-black text-4xl md:text-5xl text-on-surface uppercase tracking-tight mb-2">
            Energy Analysis
            <br />
            <span className="italic text-primary-container">Results</span>
          </h1>
          <p className="font-label text-sm text-on-surface-variant uppercase tracking-wider">
            Comprehensive renewable energy assessment
          </p>
        </div>

        {/* Recommendation Card */}
        <RecommendationCard 
          type="solar"
          efficiency={98.4}
          confidence={95}
          reasoning="Based on current solar irradiance levels and optimal panel positioning, this location demonstrates exceptional potential for solar energy generation. The consistent sunlight exposure throughout the year makes solar the most viable renewable energy option."
        />

        {/* Generation Comparison Chart */}
        <ComparisonChart />

        {/* ROI Calculator */}
        <ROICalculator />

        {/* Technical Breakdown Bento */}
        <div>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase tracking-tight mb-6">
            Technical Breakdown
          </h2>
          <TechnicalBento />
        </div>

      </div>
    </div>
  );
}
