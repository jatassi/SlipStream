import type { TargetsSteps } from "../api/gen/model";

export type StepsNumber =
  | "loudnessLufs"
  | "truePeakDb"
  | "loudnessRange"
  | "stereoKbps"
  | "ac3Kbps";

/** After download choices as typed; the numbers are text until they're sent. */
export type StepsDraft = Omit<TargetsSteps, StepsNumber> & { readonly [N in StepsNumber]: string };

export type StepsChange = (change: Partial<StepsDraft>) => void;

type Range = { readonly least: number; readonly most: number; readonly whole: boolean };

const ranges: { readonly [N in StepsNumber]: Range } = {
  loudnessLufs: { least: -70, most: -5, whole: false },
  truePeakDb: { least: -9, most: 0, whole: false },
  loudnessRange: { least: 1, most: 50, whole: false },
  stereoKbps: { least: 96, most: 320, whole: true },
  ac3Kbps: { least: 192, most: 640, whole: true },
};

const numbers = [
  "loudnessLufs",
  "truePeakDb",
  "loudnessRange",
  "stereoKbps",
  "ac3Kbps",
] as const satisfies readonly StepsNumber[];

const noSteps: TargetsSteps = {
  container: "keep",
  dropLanguages: false,
  dropCommentary: false,
  addStereo: false,
  addAc3: false,
  dolbyVision7To81: false,
  loudnessLufs: -24,
  truePeakDb: -2,
  loudnessRange: 7,
  stereoKbps: 192,
  ac3Kbps: 640,
  runOnNodeId: null,
};

export const stepsDraftOf = (saved: TargetsSteps | null): StepsDraft => {
  const steps = saved ?? noSteps;
  return {
    ...steps,
    loudnessLufs: String(steps.loudnessLufs),
    truePeakDb: String(steps.truePeakDb),
    loudnessRange: String(steps.loudnessRange),
    stereoKbps: String(steps.stereoKbps),
    ac3Kbps: String(steps.ac3Kbps),
  };
};

/** Whether the choices change anything: a container other than keep, or a switch on. */
export const stepsOn = (steps: StepsDraft): boolean =>
  steps.container !== "keep" ||
  steps.dropLanguages ||
  steps.dropCommentary ||
  steps.addStereo ||
  steps.addAc3 ||
  steps.dolbyVision7To81;

export function stepsNumberProblem(steps: StepsDraft, field: StepsNumber): string | undefined {
  const { least, most, whole } = ranges[field];
  const text = steps[field].trim();
  const value = Number(text);
  const fits = text !== "" && (whole ? Number.isInteger(value) : Number.isFinite(value));
  return fits && value >= least && value <= most
    ? undefined
    : `Enter a ${whole ? "whole " : ""}number from ${String(least)} to ${String(most)}.`;
}

/** Whether choices that are on have a number out of range; numbers of choices all off aren't sent. */
export const stepsProblem = (steps: StepsDraft): boolean =>
  stepsOn(steps) && numbers.some((field) => stepsNumberProblem(steps, field) !== undefined);

/** The body's steps: sent only while a choice is on, as the server deletes choices left out. */
export const stepsBody = (steps: StepsDraft): { steps?: TargetsSteps } =>
  stepsOn(steps)
    ? {
        steps: {
          ...steps,
          loudnessLufs: Number(steps.loudnessLufs),
          truePeakDb: Number(steps.truePeakDb),
          loudnessRange: Number(steps.loudnessRange),
          stereoKbps: Number(steps.stereoKbps),
          ac3Kbps: Number(steps.ac3Kbps),
        },
      }
    : {};
