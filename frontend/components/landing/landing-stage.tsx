"use client";

import { useRef, type ReactNode } from "react";
import { motion, useScroll, useTransform } from "framer-motion";

// Product stage under the hero: starts slightly small and tilted back, then
// settles flat as it scrolls into view. MotionConfig's reducedMotion ("user")
// in LandingMotionConfig turns the transform off for those who opt out.
export function LandingStage({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const { scrollYProgress } = useScroll({ target: ref, offset: ["start end", "start 35%"] });
  const scale = useTransform(scrollYProgress, [0, 1], [0.92, 1]);
  const rotateX = useTransform(scrollYProgress, [0, 1], [10, 0]);

  return (
    <div ref={ref}>
      <motion.div style={{ transformPerspective: 1600, scale, rotateX }}>{children}</motion.div>
    </div>
  );
}
