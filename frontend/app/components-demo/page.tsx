'use client';

import { Button, Card, Input, Badge, MetricCard, ProgressBar } from '@/components/ui';

export default function ComponentsDemo() {
  return (
    <div className="min-h-screen bg-background p-8">
      <div className="max-w-7xl mx-auto space-y-12">
        
        {/* Header */}
        <div className="text-center">
          <h1 className="font-headline font-black text-4xl text-primary-container uppercase tracking-tight mb-2">
            Voltage Noir Components
          </h1>
          <p className="font-label text-on-surface-variant">
            Core UI Component Library
          </p>
        </div>

        {/* Buttons */}
        <section>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase mb-4">
            Buttons
          </h2>
          <div className="flex flex-wrap gap-4">
            <Button variant="primary">Primary Button</Button>
            <Button variant="secondary">Secondary Button</Button>
            <Button variant="icon">
              <span className="material-symbols-outlined">settings</span>
            </Button>
            <Button variant="primary" disabled>Disabled</Button>
          </div>
        </section>

        {/* Badges */}
        <section>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase mb-4">
            Badges
          </h2>
          <div className="flex flex-wrap gap-4">
            <Badge variant="live" animated>Live</Badge>
            <Badge variant="active">Active</Badge>
            <Badge variant="nominal">Nominal</Badge>
            <Badge variant="warning">Warning</Badge>
            <Badge variant="error">Error</Badge>
          </div>
        </section>

        {/* Inputs */}
        <section>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase mb-4">
            Inputs
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 max-w-2xl">
            <Input label="Panel Area" placeholder="20" unit="m²" />
            <Input label="Efficiency" placeholder="18" unit="%" />
            <Input label="With Error" error="Value must be greater than 0" />
            <Input label="Success State" success placeholder="Valid input" />
          </div>
        </section>

        {/* Progress Bars */}
        <section>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase mb-4">
            Progress Bars
          </h2>
          <div className="space-y-4 max-w-2xl">
            <ProgressBar value={75} color="primary" showPercentage />
            <ProgressBar value={50} color="secondary" showPercentage />
            <ProgressBar value={90} color="tertiary" showPercentage />
            <ProgressBar value={30} color="primary" height="lg" />
          </div>
        </section>

        {/* Cards */}
        <section>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase mb-4">
            Cards
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <Card variant="standard">
              <h3 className="font-headline font-bold text-lg text-on-surface mb-2">
                Standard Card
              </h3>
              <p className="font-body text-on-surface-variant text-sm">
                Basic card with black border and hard shadow.
              </p>
            </Card>
            
            <Card variant="highlighted" borderColor="primary">
              <h3 className="font-headline font-bold text-lg text-primary-container mb-2">
                Highlighted Card
              </h3>
              <p className="font-body text-on-surface-variant text-sm">
                Card with primary green border and shadow.
              </p>
            </Card>
            
            <Card variant="highlighted" borderColor="cyan">
              <h3 className="font-headline font-bold text-lg text-[#00daf3] mb-2">
                Cyan Card
              </h3>
              <p className="font-body text-on-surface-variant text-sm">
                Card with cyan border for wind energy data.
              </p>
            </Card>
          </div>
        </section>

        {/* Metric Cards */}
        <section>
          <h2 className="font-headline font-black text-2xl text-on-surface uppercase mb-4">
            Metric Cards
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <MetricCard
              label="Est. Production"
              value="1.2"
              unit="MWh"
              color="primary"
              icon={<span className="material-symbols-outlined text-3xl">bolt</span>}
            >
              <ProgressBar value={85} color="primary" />
            </MetricCard>
            
            <MetricCard
              label="Solar Irradiance"
              value="842"
              unit="W/m²"
              color="secondary"
              icon={<span className="material-symbols-outlined text-3xl">wb_sunny</span>}
            />
            
            <MetricCard
              label="Wind Velocity"
              value="18.5"
              unit="m/s"
              color="tertiary"
              icon={<span className="material-symbols-outlined text-3xl">air</span>}
            >
              <ProgressBar value={65} color="tertiary" />
            </MetricCard>
          </div>
        </section>

      </div>
    </div>
  );
}
