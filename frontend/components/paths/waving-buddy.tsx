import { BUDDY_COPY } from "@/lib/constants";

const SKIN = "var(--buddy-skin)";
const SHADE = "var(--buddy-skin-shade)";
const HAIR = "var(--buddy-hair)";
const HOODIE = "var(--buddy-hoodie)";
const HOODIE_SHADE = "var(--buddy-hoodie-shade)";

/** A friendly study buddy in a hoodie who blinks and waves. Colours are illustration tokens; motion stops for reduced-motion users. */
export function WavingBuddy({ className }: { className?: string }) {
  return (
    // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- inline SVG needs its theme tokens and animation; an <img> would lose both
    <svg aria-label={BUDDY_COPY.mascotLabel} className={className} role="img" viewBox="0 0 172 160">
      <circle className="fill-muted" cx="86" cy="80" r="76" />

      {/* hoodie */}
      <path d="M26 160C26 124 50 108 80 108s54 16 54 52z" fill={HOODIE} />
      <path d="M58 110c6 14 38 14 44 0l-4-3c-6 10-30 10-36 0z" fill={HOODIE_SHADE} />
      <path d="M72 122v14M88 122v14" fill="none" stroke={HOODIE_SHADE} strokeLinecap="round" strokeWidth="3" />

      {/* neck and ears */}
      <rect fill={SHADE} height="22" rx="8" width="20" x="70" y="92" />
      <circle cx="46" cy="78" fill={SKIN} r="7" />
      <circle cx="114" cy="78" fill={SKIN} r="7" />
      <circle cx="46" cy="79" fill={SHADE} r="3" />
      <circle cx="114" cy="79" fill={SHADE} r="3" />

      {/* face */}
      <ellipse cx="80" cy="74" fill={SKIN} rx="34" ry="38" />

      {/* hair */}
      <path d="M45 74C39 44 58 28 82 28c26 0 42 18 34 46-5-12-12-20-26-24-14 8-30 10-45 24z" fill={HAIR} />
      <path d="M92 31c10 2 18 8 22 16-8-4-16-5-24-3z" fill={HAIR} opacity="0.6" />

      {/* brows, eyes */}
      <path d="M60 62q8-6 16-1M84 61q8-5 16 1" fill="none" stroke={HAIR} strokeLinecap="round" strokeWidth="3.2" />
      <g className="buddy-blink">
        <ellipse cx="67" cy="73" fill={HAIR} rx="4.6" ry="6" />
        <ellipse cx="93" cy="73" fill={HAIR} rx="4.6" ry="6" />
        <circle cx="68.6" cy="70.6" fill="white" r="1.8" />
        <circle cx="94.6" cy="70.6" fill="white" r="1.8" />
      </g>

      {/* cheeks, nose, smile */}
      <circle cx="56" cy="87" fill="var(--buddy-blush)" opacity="0.4" r="6" />
      <circle cx="104" cy="87" fill="var(--buddy-blush)" opacity="0.4" r="6" />
      <path d="M80 77c-3 7-3 9 1 9" fill="none" stroke={SHADE} strokeLinecap="round" strokeWidth="2.2" />
      <path d="M66 92c4 14 24 14 28 0z" fill="var(--buddy-mouth)" />
      <path d="M68 92h24c-1 3-5 4-12 4s-11-1-12-4z" fill="white" />

      {/* waving arm */}
      <g className="wave-arm">
        <path d="M118 140c4-14 8-26 14-38" fill="none" stroke={HOODIE} strokeLinecap="round" strokeWidth="22" />
        <path d="M130 106l2-5" fill="none" stroke={HOODIE_SHADE} strokeLinecap="round" strokeWidth="6" />
        <g transform="rotate(14 138 84)">
          <rect fill={SKIN} height="26" rx="5" width="20" x="128" y="68" />
          <rect fill={SKIN} height="18" rx="3.4" width="6.4" x="128" y="54" />
          <rect fill={SKIN} height="22" rx="3.4" width="6.4" x="134.8" y="48" />
          <rect fill={SKIN} height="20" rx="3.4" width="6.4" x="141.6" y="51" />
          <rect fill={SKIN} height="15" rx="3.4" width="6" x="148" y="58" />
          <rect fill={SKIN} height="14" rx="3.4" transform="rotate(-48 128 84)" width="6.4" x="124" y="76" />
        </g>
      </g>
    </svg>
  );
}
