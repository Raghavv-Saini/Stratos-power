# Voltage Noir - Quick Start Implementation Guide

## 🚀 Get Started in 5 Steps

### Step 1: Set Up Tailwind Config (5 minutes)

```bash
cd frontend
cp tailwind.config.extracted.js tailwind.config.js
```

### Step 2: Add Custom CSS (2 minutes)

Add to `frontend/app/globals.css`:

```css
@import './voltage-noir.css';
```

### Step 3: Add Fonts to Layout (3 minutes)

Update `frontend/app/layout.tsx`:

```tsx
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="dark">
      <head>
        <link 
          href="https://fonts.googleapis.com/css2?family=Inter:wght@400;700;800;900&family=Space+Grotesk:wght@300;500;700&display=swap" 
          rel="stylesheet"
        />
        <link 
          href="https://fonts.googleapis.com/css2?family=Material+Symbols+Outlined:wght,FILL@100..700,0..1&display=swap" 
          rel="stylesheet"
        />
      </head>
      <body className="bg-background text-on-background font-body">
        {children}
      </body>
    </html>
  )
}
```

### Step 4: Install Dependencies (2 minutes)

```bash
npm install @tailwindcss/forms recharts
```

### Step 5: Create First Component (10 minutes)

Create `frontend/components/ui/Button.tsx`:

```tsx
import React from 'react';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'icon';
  children: React.ReactNode;
}

export function Button({ 
  variant = 'primary', 
  children, 
  className = '', 
  ...props 
}: ButtonProps) {
  const baseClasses = 'font-headline font-black uppercase tracking-tighter transition-all duration-150';
  
  const variantClasses = {
    primary: 'bg-primary-container text-on-primary-container px-4 py-2 border-2 border-black hard-shadow active-press',
    secondary: 'bg-secondary-container text-on-secondary-container px-4 py-2 border-2 border-black hard-shadow active-press',
    icon: 'text-on-background hover:bg-[#00FF41] hover:text-black p-2',
  };

  return (
    <button 
      className={`${baseClasses} ${variantClasses[variant]} ${className}`}
      {...props}
    >
      {children}
    </button>
  );
}
```

---

## 📋 Component Creation Checklist

### Core UI Components (Create in `frontend/components/ui/`)

- [ ] `Button.tsx` - Primary, secondary, icon variants
- [ ] `Card.tsx` - Standard card with hard shadow
- [ ] `MetricCard.tsx` - Card with icon, label, value, unit
- [ ] `Input.tsx` - Styled input with label
- [ ] `Badge.tsx` - Status badges (Live, Active, etc.)
- [ ] `ProgressBar.tsx` - Horizontal progress indicator

### Navigation Components (Create in `frontend/components/`)

- [ ] `Navigation.tsx` - Top navigation bar
- [ ] `BottomNav.tsx` - Mobile bottom navigation
- [ ] `Footer.tsx` - Footer component

### Chart Components (Create in `frontend/components/charts/`)

- [ ] `BarChart.tsx` - Stacked/grouped bar chart
- [ ] `LineChart.tsx` - Line chart with gradients
- [ ] `ComparisonChart.tsx` - Solar vs Wind comparison

### Page-Specific Components (Create in `frontend/components/`)

- [ ] `MapVisualization.tsx` - Interactive map
- [ ] `ConfigSidebar.tsx` - Energy configuration panel
- [ ] `SensorTable.tsx` - Real-time sensor data table
- [ ] `Terminal.tsx` - System log terminal
- [ ] `RecommendationCard.tsx` - Energy recommendation display

---

## 🎨 Quick Reference: Color Usage

```tsx
// Primary Actions & Solar
className="bg-primary-container text-on-primary-container"
// #00FF41 (neon green)

// Wind & Tertiary
className="bg-tertiary-fixed-dim"
// #00daf3 (electric cyan)

// Secondary & Warnings
className="bg-secondary-container"
// #c3f400 (yellow-green)

// Cards & Surfaces
className="bg-surface-container-highest"
// #353534 (dark gray)

// Inputs
className="bg-surface-container-lowest"
// #0e0e0e (almost black)

// Borders
className="border-2 border-black"
// #000000 (pure black)

// Shadows
className="hard-shadow"
// 4px 4px 0px 0px #000

className="hard-shadow-primary"
// 4px 4px 0px 0px #00FF41
```

---

## 📱 Page Structure Template

```tsx
// frontend/app/page.tsx (Home)
import { Navigation } from '@/components/Navigation'
import { BottomNav } from '@/components/BottomNav'
import { MapVisualization } from '@/components/MapVisualization'
import { ConfigSidebar } from '@/components/ConfigSidebar'

export default function HomePage() {
  return (
    <>
      <Navigation activeTab="dashboard" />
      
      <main className="min-h-screen p-4 md:p-8 flex flex-col md:flex-row gap-8">
        <ConfigSidebar />
        <MapVisualization />
      </main>
      
      <BottomNav activeTab="dashboard" />
    </>
  )
}
```

---

## 🔧 Utility Classes to Add

Add these to `frontend/app/voltage-noir.css`:

```css
/* Already included, but here's the reference */

.hard-shadow {
  box-shadow: 4px 4px 0px 0px #000;
}

.hard-shadow-primary {
  box-shadow: 4px 4px 0px 0px #00ff41;
}

.hard-shadow-cyan {
  box-shadow: 4px 4px 0px 0px #00daf3;
}

.hard-shadow-secondary {
  box-shadow: 4px 4px 0px 0px #c3f400;
}

.active-press:active {
  transform: translate(2px, 2px);
  box-shadow: 0px 0px 0px 0px #000;
}

.grid-bg {
  background-image: radial-gradient(circle, #1a1a1a 1px, transparent 1px);
  background-size: 20px 20px;
}
```

---

## 📊 Chart Configuration Example

```tsx
// frontend/components/charts/BarChart.tsx
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend } from 'recharts';

const data = [
  { month: 'Jan', solar: 450, wind: 420 },
  { month: 'Feb', solar: 480, wind: 380 },
  // ... more data
];

export function EnergyBarChart() {
  return (
    <BarChart width={600} height={400} data={data}>
      <CartesianGrid strokeDasharray="3 3" stroke="#353534" />
      <XAxis dataKey="month" stroke="#e5e2e1" />
      <YAxis stroke="#e5e2e1" />
      <Tooltip 
        contentStyle={{ 
          backgroundColor: '#131313', 
          border: '2px solid #00FF41' 
        }} 
      />
      <Legend />
      <Bar dataKey="solar" fill="#c3f400" stroke="#000" strokeWidth={2} />
      <Bar dataKey="wind" fill="#00daf3" stroke="#000" strokeWidth={2} />
    </BarChart>
  );
}
```

---

## 🎯 Implementation Order

### Week 1: Foundation
1. ✅ Set up Tailwind config
2. ✅ Add custom CSS
3. ✅ Add fonts
4. Create Button component
5. Create Card component
6. Create Navigation components

### Week 2: Home Page
1. Create MapVisualization component
2. Create ConfigSidebar component
3. Create MetricCard component
4. Build Home page layout
5. Test responsive design

### Week 3: Results & Analysis
1. Create BarChart component
2. Create LineChart component
3. Create SensorTable component
4. Build Results page
5. Build Analysis page

### Week 4: Forecast & Polish
1. Build Forecast page
2. Create Terminal component
3. Add loading states
4. Add error handling
5. Final responsive testing

---

## 🐛 Common Issues & Solutions

### Issue: Fonts not loading
**Solution:** Check that font links are in `<head>` tag, not in `<body>`

### Issue: Shadows not showing
**Solution:** Ensure `voltage-noir.css` is imported in `globals.css`

### Issue: Colors not working
**Solution:** Verify Tailwind config is using the extracted config

### Issue: Mobile nav not showing
**Solution:** Check `md:hidden` class is applied to BottomNav

### Issue: Charts not rendering
**Solution:** Install recharts: `npm install recharts`

---

## ✅ Ready to Code!

You now have:
- ✅ Complete design system (8 screens)
- ✅ Tailwind configuration
- ✅ Custom CSS utilities
- ✅ Component specifications
- ✅ Implementation roadmap
- ✅ Quick start guide

**Start with the Button component and work your way up!**

Need help? Check:
- `VOLTAGE_NOIR_COMPLETE_SCREENS.md` - Full screen breakdown
- `VOLTAGE_NOIR_IMPLEMENTATION_GUIDE.md` - Detailed component examples
- HTML prototypes from Stiche - Reference for exact styling

Happy coding! 🚀
