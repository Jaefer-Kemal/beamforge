import React from 'react';
import { Familjen_Grotesk } from 'next/font/google';
import './landing.css';
import { LandingNavbar } from '../components/landing/LandingNavbar';
import { LandingHero } from '../components/landing/LandingHero';
import { LandingGrader } from '../components/landing/LandingGrader';
import { LandingPath } from '../components/landing/LandingPath';
import { LandingCapstone } from '../components/landing/LandingCapstone';
import { LandingFooterCTA } from '../components/landing/LandingFooterCTA';

const landingFont = Familjen_Grotesk({
  subsets: ['latin'],
  weight: ['400', '500', '600', '700'],
  variable: '--font-lp',
  display: 'swap',
});

export default function LandingPage() {
  return (
    <div className={`lp ${landingFont.variable}`}>
      <LandingNavbar />
      <main>
        <LandingHero />
        <LandingGrader />
        <LandingPath />
        <LandingCapstone />
        <LandingFooterCTA />
      </main>
    </div>
  );
}
