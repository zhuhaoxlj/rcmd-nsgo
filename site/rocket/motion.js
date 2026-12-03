import { MathUtils } from './vendor/three.core.min.js';

const greeting = { period: 6.4, lift: 1.8, raised: 2.34, lower: 3.20, rest: 3.72 };

export function updateFlightPose(time, flight, wavingArm, wavingPaw) {
  const phase = time % greeting.period;
  const lift = MathUtils.smootherstep(phase, greeting.lift, greeting.raised);
  const lower = 1 - MathUtils.smootherstep(phase, greeting.lower, greeting.rest);
  const raised = lift * lower;
  const waveProgress = MathUtils.clamp((phase - greeting.raised) / (greeting.lower - greeting.raised), 0, 1);
  const wave = Math.sin(waveProgress * Math.PI * 4) * Math.sin(waveProgress * Math.PI);

  // The turn is muted during the greeting so the raised paw stays in view.
  const bank = time * 0.96;
  const pitch = 0.11 + Math.sin(bank) * 0.24;
  const yaw = -0.08 + Math.sin(bank * 0.76) * 0.34;
  flight.position.set(-0.015 + Math.sin(time * 1.04) * 0.10, 0.34 + Math.sin(time * 1.63) * 0.16, 0);
  flight.rotation.set(
    MathUtils.lerp(pitch, 0.09, raised * 0.77),
    MathUtils.lerp(yaw, -0.16, raised * 0.77),
    0.48 + Math.sin(time * 1.31) * 0.075,
  );

  wavingArm.position.set(raised * 0.057, raised * 0.145, raised * 0.27);
  wavingArm.rotation.set(0, raised * -0.28, raised * 2.48 + wave * 0.24);
  wavingPaw.rotation.set(0, wave * 0.42, wave * 0.37);
}
