import type { SVGProps } from 'react';

/** Soroban mark: frame + upper bead + lower beads, in brand colours. */
export function BrandMark(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 40 40" fill="none" aria-hidden="true" {...props}>
      <rect x="2" y="2" width="36" height="36" rx="10" fill="#1c2a33" />
      <path d="M9 9v22M31 9v22M9 23h22" stroke="#f3efe4" strokeOpacity="0.35" strokeWidth="1.4" strokeLinecap="round" />
      <circle cx="14.5" cy="16" r="3.1" fill="#d9a441" />
      <circle cx="25.5" cy="16" r="3.1" fill="#f3efe4" fillOpacity="0.25" />
      <circle cx="14.5" cy="27.5" r="3.1" fill="#b23a2b" />
      <circle cx="25.5" cy="27.5" r="3.1" fill="#d9a441" />
      <circle cx="20" cy="16" r="3.1" fill="#b23a2b" />
    </svg>
  );
}

/** Decorative abacus illustration for the hero. */
export function AbacusArt(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 420 260" fill="none" aria-hidden="true" {...props}>
      <defs>
        <linearGradient id="frame" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#34434d" />
          <stop offset="1" stopColor="#1c2a33" />
        </linearGradient>
        <linearGradient id="beadGold" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#ecc36b" />
          <stop offset="1" stopColor="#c08a2a" />
        </linearGradient>
        <linearGradient id="beadRed" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#cf5a48" />
          <stop offset="1" stopColor="#8f2a1d" />
        </linearGradient>
        <filter id="beadShadow" x="-30%" y="-30%" width="160%" height="160%">
          <feDropShadow dx="0" dy="3" stdDeviation="2.4" floodColor="#1c2a33" floodOpacity="0.28" />
        </filter>
      </defs>

      {/* frame */}
      <rect x="14" y="12" width="392" height="236" rx="18" fill="url(#frame)" filter="url(#beadShadow)" />
      <rect x="30" y="28" width="360" height="204" rx="8" fill="#26343d" />

      {/* rods */}
      {[70, 126, 182, 238, 294, 350].map((x) => (
        <line key={x} x1={x} y1="28" x2={x} y2="232" stroke="#8b7e66" strokeOpacity="0.55" strokeWidth="2.4" strokeLinecap="round" />
      ))}

      {/* reckoning bar */}
      <rect x="30" y="90" width="360" height="9" rx="3" fill="#4a5a64" />

      {/* upper deck: one bead per rod (value 5) */}
      {[
        { x: 70, down: true },
        { x: 126, down: false },
        { x: 182, down: true },
        { x: 238, down: false },
        { x: 294, down: true },
        { x: 350, down: false },
      ].map(({ x, down }) => (
        <ellipse
          key={`u${x}`}
          cx={x}
          cy={down ? 74 : 50}
          rx="19"
          ry="12"
          fill={down ? 'url(#beadRed)' : 'url(#beadGold)'}
          filter="url(#beadShadow)"
        />
      ))}

      {/* lower deck: four beads per rod (value 1) */}
      {[70, 126, 182, 238, 294, 350].map((x, rod) => (
        <g key={`l${x}`}>
          {[0, 1, 2, 3].map((i) => {
            const raisedForRod = (rod + i) % 4 === 0 ? 1 : 0;
            const cy = 180 - raisedForRod * 26 - (i === 0 ? raisedForRod * 4 : 0) - (i >= 1 ? (raisedForRod ? 14 : 0) : 0) + (i === 0 ? -6 : 0);
            const up = (rod % 3 === 0 && i < 2) || (rod % 3 === 1 && i === 0);
            const y = up ? 112 + i * 20 : 150 + i * 20;
            void cy;
            return (
              <ellipse
                key={i}
                cx={x}
                cy={y}
                rx="19"
                ry="12"
                fill={i === 2 && rod % 2 === 0 ? 'url(#beadGold)' : 'url(#beadRed)'}
                filter="url(#beadShadow)"
                opacity={0.96}
              />
            );
          })}
        </g>
      ))}

      {/* chalk ticks */}
      <text x="392" y="246" textAnchor="end" fill="#f3efe4" fillOpacity="0.4" fontSize="11" fontFamily="Literata, serif" fontStyle="italic">
        1 · 5 · 10
      </text>
    </svg>
  );
}

export function IconDownload(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" aria-hidden="true" {...props}>
      <path d="M10 3v9m0 0 3.2-3.2M10 12 6.8 8.8M4 14.5v1.2c0 .7.6 1.3 1.3 1.3h9.4c.7 0 1.3-.6 1.3-1.3v-1.2" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function IconTrash(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" aria-hidden="true" {...props}>
      <path d="M4 6h12M8 6V4.5c0-.6.4-1 1-1h2c.6 0 1 .4 1 1V6m-6.5 0 .6 9.1c.1.7.6 1.1 1.2 1.1h5.4c.6 0 1.1-.4 1.2-1.1L15 6" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function IconSearch(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" aria-hidden="true" {...props}>
      <circle cx="9" cy="9" r="5.5" stroke="currentColor" strokeWidth="1.6" />
      <path d="m13.5 13.5 3 3" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
    </svg>
  );
}

export function IconSpark(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" aria-hidden="true" {...props}>
      <path d="M10 2.5 11.7 7l4.8 1.7-4.8 1.7L10 15l-1.7-4.6L3.5 8.7 8.3 7 10 2.5Z" fill="currentColor" />
      <path d="M15.5 13.5 16.3 15.4 18.2 16.2 16.3 17 15.5 18.9 14.7 17 12.8 16.2 14.7 15.4 15.5 13.5Z" fill="currentColor" opacity="0.6" />
    </svg>
  );
}

export function IconRefresh(props: SVGProps<SVGSVGElement>) {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" aria-hidden="true" {...props}>
      <path d="M16.2 10a6.2 6.2 0 1 1-1.9-4.5M16.3 3.5v3.2h-3.2" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
