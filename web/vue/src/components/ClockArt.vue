<template>
  <svg viewBox="0 0 480 480" fill="none" aria-hidden="true">
    <defs>
      <linearGradient id="dial" x1="0" y1="0" x2=".8" y2="1">
        <stop stop-color="#fffef4" /><stop offset="1" stop-color="#daf0e5" />
      </linearGradient>
      <filter id="shadow" x="-60%" y="-60%" width="220%" height="250%">
        <feDropShadow dx="0" dy="14" stdDeviation="12" flood-color="#062e2a" flood-opacity=".36" />
      </filter>
    </defs>
    <g stroke="#a1edd4">
      <circle cx="240" cy="240" r="193" opacity=".25" stroke-dasharray="3 6" />
      <circle cx="240" cy="240" r="155" opacity=".28" />
      <circle cx="240" cy="240" r="145" opacity=".14" stroke-width="16" />
      <path d="M-3 267h42q10 0 10-10v-24q0-10 10-10h63m247 15h49q12 0 12-12v-7q0-10 10-10h44M183 121V80a14 14 0 0 1 14-14h114m-7 285v45q0 12-12 12h-49q-12 0-12 12v63" stroke-dasharray="4 4" opacity=".55" />
      <path d="M102 128h14m-7-7v14m245 8h14m-7-7v14M129 391h15m-7-7v14m258-126h12m-6-6v12" stroke-linecap="round" opacity=".7" stroke-width="2"/>
    </g>
    <circle cx="310" cy="60" r="6" fill="#ffbf74"/>
    <circle cx="52" cy="282" r="5" fill="#8ce3c0"/>
    <circle cx="231" cy="433" r="5" fill="#8ce3c0"/>
    <g filter="url(#shadow)">
      <circle cx="240" cy="247" r="129" fill="#8cbfac" />
      <circle cx="240" cy="240" r="129" fill="url(#dial)" stroke="white" stroke-width="2" />
      <g transform="translate(240 240)" stroke-linecap="round">
        <path v-for="n in 60" :key="n" :transform="'rotate(' + n * 6 + ')'" :d="n % 5 ? 'M0 -111v4' : 'M0 -111v10'"
              :stroke="n % 5 ? '#96bbb0' : '#1d6056'" :stroke-width="n % 5 ? 2 : 4" />
        <path d="M-53-32 0 0 62-51" stroke="#103e36" stroke-width="11" stroke-linejoin="round"/>
        <path d="M-9-18 42 83" stroke="#f0874d" stroke-width="3.5"/>
        <circle r="9" fill="#103e36"/><circle r="4" fill="#ffbe7a"/>
      </g>
    </g>
    <g filter="url(#shadow)" transform="translate(309 74) rotate(8 43 41)">
      <rect width="90" height="82" rx="17" fill="#ffcb83"/>
      <rect y="21" width="90" height="61" rx="15" fill="#fffdf3"/>
      <path d="M0 21h90v15H0z" fill="#fffdf3"/>
      <path d="M23 -4v14m44-14v14" stroke="#144d42" stroke-width="7" stroke-linecap="round"/>
      <path v-for="i in 2" :key="i" :d="'M22 '+(19+i*21)+'h46'" stroke="#a9ccc0" stroke-width="10" stroke-linecap="round" stroke-dasharray="0.1 22"/>
      <circle cx="66" cy="61" r="7" fill="#1d966c"/>
    </g>
    <g filter="url(#shadow)" transform="translate(45 306) rotate(-8 80 32)">
      <rect width="162" height="64" rx="16" fill="#f5fff9"/>
      <circle cx="33" cy="32" r="17" fill="#35aa7d"/>
      <path d="m25 32 6 6 10-12" stroke="#fff" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"/>
      <path d="M68 24h66" stroke="#246459" stroke-width="7" stroke-linecap="round"/>
      <path d="M68 41h42" stroke="#b1ccc3" stroke-width="6" stroke-linecap="round"/>
    </g>
    <g transform="translate(351 322)" filter="url(#shadow)">
      <rect width="53" height="53" rx="15" fill="#a1edca"/>
      <path d="m13 18 9 8-9 8m14 0h12" stroke="#114b3e" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"/>
    </g>
  </svg>
</template>
