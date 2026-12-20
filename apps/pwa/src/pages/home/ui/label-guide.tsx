import { useId } from 'react';

export function LabelGuide() {
  const id = useId();
  return (
    <svg viewBox="0 0 300 180" width="100%" height="100%" aria-hidden="true">
      <defs>
        <linearGradient id={id}>
          <stop stopColor="#44816a" />
          <stop offset=".23" stopColor="#619b7d" />
          <stop offset=".62" stopColor="#3a775d" />
          <stop offset="1" stopColor="#245641" />
        </linearGradient>
      </defs>
      <ellipse cx="149" cy="166" rx="66" ry="5" fill="#34644e" opacity=".14" />
      <g fill="#649676" opacity=".16">
        <circle cx="142" cy="93" r="79" />
        <circle cx="230" cy="130" r="22" />
        <circle cx="52" cy="47" r="12" />
      </g>
      <path fill="#629e70" d="M107 154Q63 149 52 102Q93 111 107 154Z" />
      <path fill="#89b28a" d="M111 161Q75 171 43 139Q85 132 111 161Z" />
      <path fill="#7aaa75" d="M198 154Q195 91 250 83Q245 125 198 154Z" />
      <path fill="#416f54" d="M188 164Q206 121 263 134Q238 163 188 164Z" />
      <g stroke="#d3e2be" strokeWidth="1.7" fill="none" strokeLinecap="round">
        <path d="M205 139 234 101m-16 24 1-13m4 8 13-5M98 150 66 117m14 15-3-9M200 156l43-16m-26 10 14 2" />
      </g>
      <rect x="128" y="12" width="44" height="23" rx="5" fill="#204839" />
      <path stroke="#537d60" strokeWidth="2" d="M129 21h42" />
      <path
        d="M127 33h46c0 11 22 8 22 25v94q0 12-13 12h-64q-13 0-13-12V58c0-17 22-14 22-25Z"
        fill={`url(#${id})`}
      />
      <rect x="111" y="58" width="78" height="86" rx="5" fill="#fdfcf1" />
      <path d="M119 69h28" stroke="#264e3f" strokeWidth="5" strokeLinecap="round" />
      <path
        stroke="#547867"
        strokeLinecap="round"
        strokeWidth="2.7"
        d="M119 81h61m-61 7h26m6 0h30m-62 7h43m5 0h13m-61 7h61m-61 7h31m5 0h25m-61 7h49"
      />
      <path
        d="M119 128v8m5-8v8m4-8v8m3-8v8m6-8v8m6-8v8m3-8v8m3-8v8m6-8v8"
        stroke="#486c56"
        strokeWidth="2"
      />
      <path
        d="M93 58V48h11m92 0h11v10m0 80v11h-11m-92 0H93v-11"
        stroke="currentColor"
        fill="none"
        strokeWidth="3"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path d="M88 98h124" stroke="#efae57" strokeWidth="4" strokeLinecap="round" />
      <path
        d="m233 47 4 10 10 3-10 4-4 10-4-10-10-4 10-3Zm-164 23 3 6 6 2-6 3-3 6-2-6-6-3 6-2Z"
        fill="#e4a654"
      />
    </svg>
  );
}
