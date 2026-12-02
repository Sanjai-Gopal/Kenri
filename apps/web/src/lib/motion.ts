/**
 * Apple Fluidity primitives (WWDC Designing Fluid Interfaces).
 * Critically damped springs by default; bounce only on momentum releases.
 */
export const SPRING_DEFAULT = {
  type: "spring" as const,
  damping: 1.0,
  response: 0.4,
};

export const SPRING_MOMENTUM = {
  type: "spring" as const,
  damping: 0.8,
  response: 0.3,
};

/** Exponential-decay momentum projection (px/s -> projected offset in px). */
export function projectVelocity(
  initialVelocityPxPerSec: number,
  decelerationRate = 0.998
): number {
  return (
    ((initialVelocityPxPerSec / 1000) * decelerationRate) /
    (1 - decelerationRate)
  );
}

/** Progressive soft boundary resistance. */
export function rubberband(
  overshoot: number,
  dimension: number,
  constant = 0.55
): number {
  return (
    (overshoot * dimension * constant) /
    (dimension + constant * Math.abs(overshoot))
  );
}
